// The global shortcut: a third page of the interface, with a field over any app.
import AppKit
import Carbon.HIToolbox
import WebKit

/// Takes the keyboard without bringing CubeTrail to the front, so the app in use gets it back when this closes.
private final class AskPanel: NSPanel {
    override var canBecomeKey: Bool { true }
    override var canBecomeMain: Bool { false }
}

final class AskWindow: NSObject, WKScriptMessageHandler, WKNavigationDelegate, NSWindowDelegate {
    /// Larger than the field: the text grows, and the shadow and the language menu need room.
    private static let size = NSSize(width: 760, height: 480)
    /// From the top of the window to the field, as in the page.
    private static let fieldTop: CGFloat = 120
    /// Where the field appears, from the top of the screen.
    private static let place: CGFloat = 0.28

    private let panel: NSPanel
    private let webView: WKWebView
    private let address: URL
    private let hotKey = HotKey()
    private let onOpen: (String) -> Void
    private var dictation: DictationBridge?

    init(address: URL, onOpen: @escaping (_ path: String) -> Void) {
        self.address = address
        self.onOpen = onOpen
        let configuration = WKWebViewConfiguration()
        configuration.preferences.tabFocusesLinks = true
        // The page tells which keys to use, so it must keep working while hidden.
        if #available(macOS 14.0, *) { configuration.preferences.inactiveSchedulingPolicy = .none }
        webView = WKWebView(frame: .zero, configuration: configuration)
        panel = AskPanel(contentRect: NSRect(origin: .zero, size: Self.size), styleMask: [.borderless, .nonactivatingPanel], backing: .buffered, defer: false)
        super.init()

        configuration.userContentController.add(self, name: "ask")
        if DictationBridge.isAvailable {
            let bridge = DictationBridge(webView: webView, isFromApp: { [address] in $0.host == address.host && $0.port == address.port })
            configuration.userContentController.add(bridge, name: "dictation")
            dictation = bridge
        }
        webView.navigationDelegate = self
        webView.setValue(false, forKey: "drawsBackground") // WebKit has no public way to be transparent on the Mac.
        panel.contentView = webView
        panel.delegate = self
        panel.title = "Ask your agents" // Read by VoiceOver.
        panel.appearance = NSAppearance(named: .darkAqua)
        panel.level = .floating
        panel.collectionBehavior = [.canJoinAllSpaces, .fullScreenAuxiliary, .ignoresCycle]
        panel.isOpaque = false
        panel.backgroundColor = .clear
        panel.hasShadow = false
        panel.hidesOnDeactivate = false
        panel.isReleasedWhenClosed = false
        hotKey.onPress = { [weak self] in self?.toggle() }
        webView.load(URLRequest(url: address))
    }

    /// While it has the keyboard, macOS counts CubeTrail as active.
    var isOpen: Bool { panel.isVisible }

    private func toggle() {
        if panel.isKeyWindow { return hide() }
        let mouse = NSEvent.mouseLocation
        guard let screen = NSScreen.screens.first(where: { $0.frame.contains(mouse) }) ?? NSScreen.main else { return }
        let top = screen.frame.maxY - screen.frame.height * Self.place + Self.fieldTop
        panel.setFrameOrigin(NSPoint(x: screen.frame.midX - Self.size.width / 2, y: top - Self.size.height))
        panel.makeKeyAndOrderFront(nil)
        panel.orderFrontRegardless()
        panel.makeFirstResponder(webView)
        webView.callAsyncJavaScript("window.dispatchEvent(new CustomEvent('cubetrail:ask'))", arguments: [:], in: nil, in: .page)
    }

    private func hide() { panel.orderOut(nil) }

    /// A click in another app closes the field. The question about the microphone does not.
    func windowDidResignKey(_ notification: Notification) {
        if dictation?.isStarting != true { hide() }
    }

    // MARK: Page

    func userContentController(_ controller: WKUserContentController, didReceive message: WKScriptMessage) {
        let origin = message.frameInfo.securityOrigin
        guard message.frameInfo.isMainFrame, origin.host == address.host, origin.port == address.port, let body = message.body as? [String: Any] else { return }
        if let shortcut = body["shortcut"] as? String { hotKey.register(shortcut) }
        if body["close"] != nil { hide() }
        if let path = body["open"] as? String {
            hide()
            onOpen(path)
        }
    }

    func webView(_ webView: WKWebView, decidePolicyFor action: WKNavigationAction, decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
        decisionHandler(action.request.url == address ? .allow : .cancel)
    }

    func webView(_ webView: WKWebView, didStartProvisionalNavigation navigation: WKNavigation!) { dictation?.cancel() }

    func webViewWebContentProcessDidTerminate(_ webView: WKWebView) {
        hide()
        webView.load(URLRequest(url: address))
    }
}

/// One combination of keys, given by macOS while another app is in front. It needs no permission and sees no other key.
private final class HotKey {
    var onPress: () -> Void = {}
    private var current: EventHotKeyRef?

    init() {
        var pressed = EventTypeSpec(eventClass: OSType(kEventClassKeyboard), eventKind: UInt32(kEventHotKeyPressed))
        InstallEventHandler(GetApplicationEventTarget(), { _, _, owner in
            guard let owner else { return OSStatus(eventNotHandledErr) }
            Unmanaged<HotKey>.fromOpaque(owner).takeUnretainedValue().onPress()
            return noErr
        }, 1, &pressed, Unmanaged.passUnretained(self).toOpaque(), nil) // Lives as long as the app.
    }

    /// Takes names of the browser, such as "Alt+Shift+Space". An empty text only removes the previous one.
    func register(_ shortcut: String) {
        if let current { UnregisterEventHotKey(current) }
        current = nil
        var names = shortcut.split(separator: "+").map(String.init)
        guard let key = names.popLast(), let code = Self.codes[key], names.count >= 2 else { return }
        let modifiers = names.reduce(0) { $0 | (Self.modifiers[$1] ?? 0) }
        let status = RegisterEventHotKey(UInt32(code), UInt32(modifiers), EventHotKeyID(signature: 0x4354_524C, id: 1), GetApplicationEventTarget(), 0, &current)
        if status != noErr { NSLog("CubeTrail could not use the shortcut: %d", status) }
    }

    private static let modifiers = ["Control": controlKey, "Alt": optionKey, "Shift": shiftKey, "Meta": cmdKey]
    private static let codes: [String: Int] = [
        "Space": kVK_Space,
        "KeyA": kVK_ANSI_A, "KeyB": kVK_ANSI_B, "KeyC": kVK_ANSI_C, "KeyD": kVK_ANSI_D, "KeyE": kVK_ANSI_E, "KeyF": kVK_ANSI_F, "KeyG": kVK_ANSI_G,
        "KeyH": kVK_ANSI_H, "KeyI": kVK_ANSI_I, "KeyJ": kVK_ANSI_J, "KeyK": kVK_ANSI_K, "KeyL": kVK_ANSI_L, "KeyM": kVK_ANSI_M, "KeyN": kVK_ANSI_N,
        "KeyO": kVK_ANSI_O, "KeyP": kVK_ANSI_P, "KeyQ": kVK_ANSI_Q, "KeyR": kVK_ANSI_R, "KeyS": kVK_ANSI_S, "KeyT": kVK_ANSI_T, "KeyU": kVK_ANSI_U,
        "KeyV": kVK_ANSI_V, "KeyW": kVK_ANSI_W, "KeyX": kVK_ANSI_X, "KeyY": kVK_ANSI_Y, "KeyZ": kVK_ANSI_Z,
        "Digit0": kVK_ANSI_0, "Digit1": kVK_ANSI_1, "Digit2": kVK_ANSI_2, "Digit3": kVK_ANSI_3, "Digit4": kVK_ANSI_4,
        "Digit5": kVK_ANSI_5, "Digit6": kVK_ANSI_6, "Digit7": kVK_ANSI_7, "Digit8": kVK_ANSI_8, "Digit9": kVK_ANSI_9,
    ]
}
