// The strip around the camera: a second page of the interface, over any app.
import AppKit
import WebKit

/// Never takes the keyboard from the app in use.
private final class IslandPanel: NSPanel {
    override var canBecomeKey: Bool { false }
    override var canBecomeMain: Bool { false }
    /// AppKit moves windows below the menu bar, which is where this one lives.
    override func constrainFrameRect(_ frame: NSRect, to screen: NSScreen?) -> NSRect { frame }
}

private final class IslandWebView: WKWebView {
    /// The window is never active, and one click must be enough.
    override func acceptsFirstMouse(for event: NSEvent?) -> Bool { true }
}

final class Island: NSObject, WKScriptMessageHandler, WKNavigationDelegate {
    /// Screens without a camera get a gap of the same size.
    private static let usualNotch: CGFloat = 180
    private static let usualHeight: CGFloat = 32
    /// Room for the curves that join the drawing to the top of the screen.
    private static let curve: CGFloat = 8
    private static let largest = NSSize(width: 600, height: 600)

    let panel: NSPanel
    let webView: WKWebView
    private let address: URL
    private let isAppInFront: () -> Bool
    private let onOpen: (String) -> Void
    private var drawing = NSRect.zero // Its x is the distance from the left edge to the camera.
    private var isHovering = false

    init(address: URL, isAppInFront: @escaping () -> Bool, onOpen: @escaping (_ path: String) -> Void) {
        self.address = address
        self.isAppInFront = isAppInFront
        self.onOpen = onOpen
        let configuration = WKWebViewConfiguration()
        // The page decides when to appear, so it must keep working while hidden.
        if #available(macOS 14.0, *) { configuration.preferences.inactiveSchedulingPolicy = .none }
        webView = IslandWebView(frame: .zero, configuration: configuration)
        panel = IslandPanel(contentRect: .zero, styleMask: [.borderless, .nonactivatingPanel], backing: .buffered, defer: false)
        super.init()

        configuration.userContentController.add(self, name: "island")
        webView.navigationDelegate = self
        webView.setValue(false, forKey: "drawsBackground") // WebKit has no public way to be transparent on the Mac.
        webView.autoresizingMask = [.width, .height]
        let content = NSView()
        content.addSubview(webView)
        content.addTrackingArea(NSTrackingArea(rect: .zero, options: [.mouseEnteredAndExited, .activeAlways, .inVisibleRect], owner: self))
        panel.contentView = content
        panel.level = NSWindow.Level(rawValue: NSWindow.Level.mainMenu.rawValue + 2)
        panel.collectionBehavior = [.canJoinAllSpaces, .stationary, .fullScreenAuxiliary, .ignoresCycle]
        panel.isOpaque = false
        panel.backgroundColor = .clear
        panel.hasShadow = false
        panel.hidesOnDeactivate = false
        panel.isReleasedWhenClosed = false

        let center = NotificationCenter.default
        for name in [NSApplication.didBecomeActiveNotification, NSApplication.didResignActiveNotification, NSWindow.willCloseNotification] {
            // Later, because a window that is closing still counts as visible.
            center.addObserver(forName: name, object: nil, queue: .main) { [weak self] _ in DispatchQueue.main.async { self?.sendState() } }
        }
        center.addObserver(forName: NSApplication.didChangeScreenParametersNotification, object: nil, queue: .main) { [weak self] _ in
            self?.place()
            self?.sendState()
        }
        webView.load(URLRequest(url: address))
    }

    // MARK: From the page

    func userContentController(_ controller: WKUserContentController, didReceive message: WKScriptMessage) {
        let origin = message.frameInfo.securityOrigin
        guard message.frameInfo.isMainFrame, origin.host == address.host, origin.port == address.port, let body = message.body as? [String: Any] else { return }
        if body["ready"] != nil { return sendState() }
        if let path = body["open"] as? String { return onOpen(path) }
        guard let left = body["left"] as? Double, let width = body["width"] as? Double, let height = body["height"] as? Double else { return }
        drawing = NSRect(x: left, y: 0, width: min(width, Self.largest.width), height: min(height, Self.largest.height))
        place()
    }

    func webView(_ webView: WKWebView, decidePolicyFor action: WKNavigationAction, decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
        decisionHandler(action.request.url == address ? .allow : .cancel)
    }

    func webViewWebContentProcessDidTerminate(_ webView: WKWebView) {
        drawing = .zero
        place()
        webView.load(URLRequest(url: address))
    }

    // MARK: To the page

    private func sendState() {
        let screen = Self.findScreen()
        let state: [String: Any] = [
            "notch": screen?.notch?.width ?? Self.usualNotch, "height": screen?.notch?.height ?? Self.usualHeight,
            "isAppActive": isAppInFront(), "isHovering": isHovering,
        ]
        webView.callAsyncJavaScript("window.dispatchEvent(new CustomEvent('cubetrail:island', { detail: state }))", arguments: ["state": state], in: nil, in: .page)
    }

    @objc(mouseEntered:) private func mouseEntered(_ event: NSEvent) { checkMouse() }
    @objc(mouseExited:) private func mouseExited(_ event: NSEvent) { checkMouse() }

    /// Also needed after a change of size, which can leave the mouse outside without an event.
    private func checkMouse() {
        // The top edge of the screen is one point above the last row of the window.
        let isInside = panel.isVisible && panel.frame.insetBy(dx: 0, dy: -1).contains(NSEvent.mouseLocation)
        guard isInside != isHovering else { return }
        isHovering = isInside
        sendState()
    }

    // MARK: Place

    private func place() {
        guard drawing.width > 0, drawing.height > 0, let screen = Self.findScreen() else {
            panel.orderOut(nil)
            return checkMouse()
        }
        let center = screen.notch?.midX ?? screen.frame.midX
        panel.setFrame(NSRect(x: center - drawing.minX - Self.curve, y: screen.frame.maxY - drawing.height, width: drawing.width + 2 * Self.curve, height: drawing.height), display: true)
        panel.orderFrontRegardless()
        checkMouse()
    }

    /// The screen with the camera, or the one with the menu bar.
    private static func findScreen() -> NSScreen? { NSScreen.screens.first { $0.notch != nil } ?? NSScreen.screens.first }
}

private extension NSScreen {
    var notch: NSRect? {
        guard safeAreaInsets.top > 0, let left = auxiliaryTopLeftArea, let right = auxiliaryTopRightArea else { return nil }
        return NSRect(x: left.maxX, y: frame.maxY - safeAreaInsets.top, width: right.minX - left.maxX, height: safeAreaInsets.top)
    }
}
