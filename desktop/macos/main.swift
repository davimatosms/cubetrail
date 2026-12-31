// CubeTrail for macOS: a native window around the server shipped inside the app.
import AppKit
import ServiceManagement
import WebKit

private let userShellTimeout: TimeInterval = 5
private let shutdownTimeout: TimeInterval = 10

/// Apps opened from the Finder do not inherit the PATH of the terminal, where git, node and others may live.
private func terminalPath() -> String? {
    let shell = Process()
    shell.executableURL = URL(fileURLWithPath: ProcessInfo.processInfo.environment["SHELL"] ?? "/bin/zsh")
    shell.arguments = ["-ilc", "printf '\\n%s' \"$PATH\""]
    shell.standardInput = FileHandle.nullDevice
    shell.standardError = FileHandle.nullDevice
    let output = Pipe()
    shell.standardOutput = output
    guard (try? shell.run()) != nil else { return nil }
    // A shell profile that waits for something must not stop the app from opening.
    DispatchQueue.global().asyncAfter(deadline: .now() + userShellTimeout) { if shell.isRunning { shell.terminate() } }
    let text = String(decoding: output.fileHandleForReading.readDataToEndOfFile(), as: UTF8.self)
    guard let path = text.split(separator: "\n").last, path.contains("/") else { return nil }
    return String(path)
}

/// Runs the bundled server and reports the address it prints when ready.
private final class Server {
    private let process = Process()
    private let output = Pipe()
    private let lifeline = Pipe() // Closes by itself if the app dies, and then the server stops.
    private var received = ""
    private var isReady = false

    func start(onReady: @escaping (URL) -> Void, onExit: @escaping (_ output: String) -> Void) throws {
        process.executableURL = Bundle.main.bundleURL.appendingPathComponent("Contents/Helpers/ade")
        var environment = ProcessInfo.processInfo.environment
        if let path = terminalPath() { environment["PATH"] = path }
        process.environment = environment
        process.currentDirectoryURL = FileManager.default.homeDirectoryForCurrentUser
        process.arguments = ["-stop-with-input"]
        process.standardInput = lifeline
        process.standardOutput = output
        process.standardError = output
        output.fileHandleForReading.readabilityHandler = { [weak self] handle in
            let data = handle.availableData
            if data.isEmpty { handle.readabilityHandler = nil; return }
            DispatchQueue.main.async { self?.receive(data, onReady: onReady) }
        }
        process.terminationHandler = { [weak self] _ in DispatchQueue.main.async { onExit(self?.received ?? "") } }
        try process.run()
    }

    /// Asks the server to finish, so that partial answers are saved, and waits for it.
    func stop() {
        guard process.isRunning else { return }
        process.terminationHandler = nil
        process.terminate()
        let deadline = Date().addingTimeInterval(shutdownTimeout)
        while process.isRunning, Date() < deadline { usleep(50_000) }
        if process.isRunning { kill(process.processIdentifier, SIGKILL) }
    }

    private func receive(_ data: Data, onReady: (URL) -> Void) {
        guard !isReady else { return }
        received += String(decoding: data, as: UTF8.self)
        guard let match = received.range(of: #"http://127\.0\.0\.1:\d+/auth\?token=\w+(?=\s)"#, options: .regularExpression),
              let address = URL(string: String(received[match])) else { return }
        isReady = true
        received = ""
        onReady(address)
    }
}

private final class AppDelegate: NSObject, NSApplicationDelegate, NSMenuDelegate, WKNavigationDelegate, WKUIDelegate, WKDownloadDelegate {
    private let server = Server()
    private var window: NSWindow!
    private var webView: WKWebView!
    private var serverPort: Int?
    private var statusItem: NSStatusItem!
    private var island: Island?
    private var ask: AskWindow?
    private var dictation: DictationBridge?
    private let loginItem = NSMenuItem(title: "Open at Login", action: #selector(toggleLoginItem), keyEquivalent: "")

    func applicationDidFinishLaunching(_ notification: Notification) {
        NSApp.mainMenu = makeMenu()
        makeWindow()
        makeStatusItem()
        if !wasOpenedAtLogin() { showWindow() }
        do {
            try server.start(onReady: { [weak self] address in
                self?.serverPort = address.port
                self?.webView.load(URLRequest(url: address))
            }, onExit: { [weak self] output in self?.showFailure(output) })
        } catch { showFailure(error.localizedDescription) }
    }

    func applicationWillTerminate(_ notification: Notification) { server.stop() }

    /// Closing the window keeps agents and schedules running, as in other Mac apps.
    func applicationShouldHandleReopen(_ sender: NSApplication, hasVisibleWindows: Bool) -> Bool {
        showWindow()
        return true
    }

    @objc private func showWindow() {
        window.makeKeyAndOrderFront(nil)
        NSApp.activate(ignoringOtherApps: true)
    }

    /// When the Mac opens CubeTrail by itself, the agents start and the window stays closed.
    private func wasOpenedAtLogin() -> Bool {
        guard let event = NSAppleEventManager.shared().currentAppleEvent, event.eventID == kAEOpenApplication else { return false }
        return event.paramDescriptor(forKeyword: keyAEPropData)?.enumCodeValue == keyAELaunchedAsLogInItem
    }

    // MARK: Menu bar

    /// The icon shows that the agents are working even with the window closed.
    private func makeStatusItem() {
        statusItem = NSStatusBar.system.statusItem(withLength: NSStatusItem.squareLength)
        statusItem.button?.image = NSImage(systemSymbolName: "cube", accessibilityDescription: "CubeTrail")
        let menu = NSMenu()
        menu.delegate = self
        loginItem.target = self
        let open = NSMenuItem(title: "Open CubeTrail", action: #selector(showWindow), keyEquivalent: "")
        open.target = self
        [open, .separator(), loginItem, .separator(), NSMenuItem(title: "Quit CubeTrail", action: #selector(NSApplication.terminate(_:)), keyEquivalent: "")].forEach(menu.addItem)
        statusItem.menu = menu
    }

    /// The user can also change this in System Settings, so it is read each time.
    func menuWillOpen(_ menu: NSMenu) { loginItem.state = SMAppService.mainApp.status == .enabled ? .on : .off }

    @objc private func toggleLoginItem() {
        do {
            switch SMAppService.mainApp.status {
            case .enabled: try SMAppService.mainApp.unregister()
            case .requiresApproval: SMAppService.openSystemSettingsLoginItems()
            default:
                try SMAppService.mainApp.register()
                if SMAppService.mainApp.status == .requiresApproval { SMAppService.openSystemSettingsLoginItems() }
            }
        } catch { showProblem("This option did not change", error) }
    }

    private func showProblem(_ title: String, _ error: Error) {
        let alert = NSAlert()
        alert.messageText = title
        alert.informativeText = error.localizedDescription
        alert.runModal()
    }

    private func makeWindow() {
        let configuration = WKWebViewConfiguration()
        configuration.preferences.tabFocusesLinks = true // Without it, Tab skips every button and link.
        webView = WKWebView(frame: .zero, configuration: configuration)
        webView.navigationDelegate = self
        webView.uiDelegate = self
        webView.underPageBackgroundColor = .black
        if DictationBridge.isAvailable {
            let bridge = DictationBridge(webView: webView, isFromApp: { [weak self] in $0.host == "127.0.0.1" && $0.port == self?.serverPort })
            configuration.userContentController.add(bridge, name: "dictation")
            dictation = bridge
        }
        window = NSWindow(contentRect: NSRect(x: 0, y: 0, width: 1280, height: 820), styleMask: [.titled, .closable, .miniaturizable, .resizable], backing: .buffered, defer: false)
        window.title = "CubeTrail"
        window.appearance = NSAppearance(named: .darkAqua)
        window.backgroundColor = .black
        window.titlebarAppearsTransparent = true
        window.isReleasedWhenClosed = false
        window.contentMinSize = NSSize(width: 480, height: 480)
        window.contentView = webView
        window.center()
        window.setFrameAutosaveName("main")
    }

    private func showFailure(_ output: String) {
        let alert = NSAlert()
        alert.alertStyle = .critical
        alert.messageText = "CubeTrail did not open"
        let detail = output.split(separator: "\n").last.map(String.init) ?? "The local server stopped."
        alert.informativeText = "If it is already open in the terminal, close it and try again.\n\n\(detail)"
        alert.runModal()
        NSApp.terminate(nil)
    }

    // MARK: Links

    /// Only the local server is shown in the window. Web pages open in the browser.
    func webView(_ webView: WKWebView, decidePolicyFor action: WKNavigationAction, decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
        guard let address = action.request.url else { return decisionHandler(.cancel) }
        if address.host == "127.0.0.1", address.port == serverPort { return decisionHandler(action.shouldPerformDownload ? .download : .allow) }
        if let frame = action.targetFrame, !frame.isMainFrame {
            // The preview of an HTML file. It has no address of its own and must not open others.
            return decisionHandler(address.absoluteString == "about:srcdoc" ? .allow : .cancel)
        }
        openInBrowser(address)
        decisionHandler(.cancel)
    }

    func webView(_ webView: WKWebView, createWebViewWith configuration: WKWebViewConfiguration, for action: WKNavigationAction, windowFeatures: WKWindowFeatures) -> WKWebView? {
        if let address = action.request.url { openInBrowser(address) }
        return nil
    }

    func webView(_ webView: WKWebView, didStartProvisionalNavigation navigation: WKNavigation!) { dictation?.cancel() }

    /// The first page signs this app in, and only then can the other windows open theirs.
    func webView(_ webView: WKWebView, didFinish navigation: WKNavigation!) {
        guard island == nil, let serverPort, let address = URL(string: "http://127.0.0.1:\(serverPort)") else { return }
        let open: (String) -> Void = { [weak self] path in
            self?.showWindow()
            self?.webView.callAsyncJavaScript("window.dispatchEvent(new CustomEvent('cubetrail:open', { detail: path }))", arguments: ["path": path], in: nil, in: .page)
        }
        island = Island(address: address.appendingPathComponent("island"), isAppInFront: { [weak self] in NSApp.isActive && self?.window.isVisible == true && self?.ask?.isOpen != true }, onOpen: open)
        ask = AskWindow(address: address.appendingPathComponent("ask"), onOpen: open)
    }

    private func openInBrowser(_ address: URL) {
        guard address.scheme == "https" || address.scheme == "http" else { return }
        NSWorkspace.shared.open(address)
    }

    // MARK: Files

    func webView(_ webView: WKWebView, runOpenPanelWith parameters: WKOpenPanelParameters, initiatedByFrame frame: WKFrameInfo, completionHandler: @escaping ([URL]?) -> Void) {
        let panel = NSOpenPanel()
        panel.allowsMultipleSelection = parameters.allowsMultipleSelection
        panel.beginSheetModal(for: window) { completionHandler($0 == .OK ? panel.urls : nil) }
    }

    func webView(_ webView: WKWebView, navigationAction: WKNavigationAction, didBecome download: WKDownload) { download.delegate = self }

    func download(_ download: WKDownload, decideDestinationUsing response: URLResponse, suggestedFilename: String, completionHandler: @escaping (URL?) -> Void) {
        let panel = NSSavePanel()
        panel.nameFieldStringValue = suggestedFilename
        panel.beginSheetModal(for: window) { [weak self] answer in
            guard answer == .OK, let destination = panel.url else { return completionHandler(nil) }
            do {
                // The panel already asked about replacing, and WebKit refuses a file that exists.
                if FileManager.default.fileExists(atPath: destination.path) { try FileManager.default.trashItem(at: destination, resultingItemURL: nil) }
                completionHandler(destination)
            } catch {
                completionHandler(nil)
                self?.showProblem("The file was not saved", error)
            }
        }
    }

    func download(_ download: WKDownload, didFailWithError error: Error, resumeData: Data?) {
        if (error as? URLError)?.code != .cancelled { showProblem("The file was not saved", error) }
    }

    // MARK: Menu

    private func makeMenu() -> NSMenu {
        let bar = NSMenu()
        func add(_ title: String, _ items: [NSMenuItem]) {
            let menu = NSMenu(title: title)
            items.forEach(menu.addItem)
            let item = NSMenuItem()
            item.submenu = menu
            bar.addItem(item)
        }
        func item(_ title: String, _ action: Selector, _ key: String) -> NSMenuItem { NSMenuItem(title: title, action: action, keyEquivalent: key) }
        add("CubeTrail", [
            item("About CubeTrail", #selector(NSApplication.orderFrontStandardAboutPanel(_:)), ""), .separator(),
            item("Hide CubeTrail", #selector(NSApplication.hide(_:)), "h"), .separator(),
            item("Quit CubeTrail", #selector(NSApplication.terminate(_:)), "q"),
        ])
        add("Edit", [
            item("Undo", Selector(("undo:")), "z"), item("Redo", Selector(("redo:")), "Z"), .separator(),
            item("Cut", #selector(NSText.cut(_:)), "x"), item("Copy", #selector(NSText.copy(_:)), "c"),
            item("Paste", #selector(NSText.paste(_:)), "v"), item("Select All", #selector(NSText.selectAll(_:)), "a"),
        ])
        add("Window", [
            item("Minimize", #selector(NSWindow.performMiniaturize(_:)), "m"), item("Close Window", #selector(NSWindow.performClose(_:)), "w"),
            item("Full Screen", #selector(NSWindow.toggleFullScreen(_:)), "f"),
        ])
        return bar
    }
}

private let delegate = AppDelegate()
NSApplication.shared.setActivationPolicy(.regular)
NSApplication.shared.delegate = delegate
NSApplication.shared.run()
