// CubeTrail for macOS: a native window around the server shipped inside the app.
import AppKit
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
    private var received = ""
    private var isReady = false

    func start(onReady: @escaping (URL) -> Void, onExit: @escaping (_ output: String) -> Void) throws {
        process.executableURL = Bundle.main.bundleURL.appendingPathComponent("Contents/Helpers/ade")
        var environment = ProcessInfo.processInfo.environment
        if let path = terminalPath() { environment["PATH"] = path }
        process.environment = environment
        process.currentDirectoryURL = FileManager.default.homeDirectoryForCurrentUser
        process.standardInput = FileHandle.nullDevice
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

private final class AppDelegate: NSObject, NSApplicationDelegate, WKNavigationDelegate, WKUIDelegate {
    private let server = Server()
    private var window: NSWindow!
    private var webView: WKWebView!
    private var serverPort: Int?

    func applicationDidFinishLaunching(_ notification: Notification) {
        NSApp.mainMenu = makeMenu()
        makeWindow()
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
        window.makeKeyAndOrderFront(nil)
        return true
    }

    private func makeWindow() {
        webView = WKWebView(frame: .zero)
        webView.navigationDelegate = self
        webView.uiDelegate = self
        webView.underPageBackgroundColor = .black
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
        window.makeKeyAndOrderFront(nil)
        NSApp.activate(ignoringOtherApps: true)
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
        if address.host == "127.0.0.1", address.port == serverPort { return decisionHandler(.allow) }
        openInBrowser(address)
        decisionHandler(.cancel)
    }

    func webView(_ webView: WKWebView, createWebViewWith configuration: WKWebViewConfiguration, for action: WKNavigationAction, windowFeatures: WKWindowFeatures) -> WKWebView? {
        if let address = action.request.url { openInBrowser(address) }
        return nil
    }

    private func openInBrowser(_ address: URL) {
        guard address.scheme == "https" || address.scheme == "http" else { return }
        NSWorkspace.shared.open(address)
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
