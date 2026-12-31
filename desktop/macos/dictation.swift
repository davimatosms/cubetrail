// Dictation in the message field. The microphone belongs to the helper in `dictation/`, never to this app.
import AppKit
import Speech
import WebKit

final class DictationBridge: NSObject, WKScriptMessageHandler {
    private static let languageKey = "dictationLanguage"
    private static let languages = ["pt-BR", "en-US"]
    private static let connectionTimeout: Int32 = 15_000 // Milliseconds.
    private static let returnTime = 1.0 // Seconds for macOS to give the focus back after its question.
    /// Changes only with the source of the helper. The same copy keeps the permission of the microphone.
    private static let sourceKey = "CubeTrailSource"

    private final class Session {
        let id: Int
        var helper: Peer?
        var isListening = false
        /// macOS is downloading the language, and the person may have gone to do something else.
        var isPreparing = false
        init(id: Int) { self.id = id }
    }

    private weak var webView: WKWebView?
    private let isFromApp: (WKSecurityOrigin) -> Bool
    private var session: Session?

    static var isAvailable: Bool {
        if #available(macOS 26.0, *) { return SpeechTranscriber.isAvailable }
        return false
    }

    init(webView: WKWebView, isFromApp: @escaping (WKSecurityOrigin) -> Bool) {
        self.webView = webView
        self.isFromApp = isFromApp
        super.init()
        // Nobody should be heard while using another window. The question about the microphone also takes the focus, before listening.
        NotificationCenter.default.addObserver(forName: NSWindow.didResignKeyNotification, object: nil, queue: .main) { [weak self] notification in
            guard let self, notification.object as? NSWindow === self.webView?.window, self.session?.isListening == true else { return }
            self.finish()
        }
    }

    /// The person may be answering macOS about the microphone.
    var isStarting: Bool { session?.isListening == false }

    // MARK: From the page

    func userContentController(_ controller: WKUserContentController, didReceive message: WKScriptMessage) {
        guard message.frameInfo.isMainFrame, isFromApp(message.frameInfo.securityOrigin), let body = message.body as? [String: Any] else { return }
        if let id = body["start"] as? Int { start(id: id, language: body["language"] as? String) }
        if body["finish"] != nil { finish() }
        if body["cancel"] != nil { cancel() }
        if body["settings"] != nil, let address = URL(string: "x-apple.systempreferences:com.apple.preference.security?Privacy_Microphone") { NSWorkspace.shared.open(address) }
    }

    /// A page that reloads leaves nobody to receive the text.
    func cancel() {
        session?.helper?.close()
        session = nil
    }

    private func finish() {
        guard let session else { return }
        if let helper = session.helper { return helper.send(["finish": true]) }
        send(["state": "idle"], from: session)
        cancel()
    }

    private func start(id: Int, language chosen: String?) {
        cancel()
        let session = Session(id: id)
        self.session = session
        if let chosen, Self.languages.contains(chosen) { UserDefaults.standard.set(chosen, forKey: Self.languageKey) }
        let usual = Locale.preferredLanguages.first?.hasPrefix("pt") == true ? "pt-BR" : "en-US"
        let language = UserDefaults.standard.string(forKey: Self.languageKey) ?? usual
        send(["state": "starting", "language": language], from: session)
        DispatchQueue.global(qos: .userInitiated).async { [weak self] in
            let helper = try? Self.openHelper(language: language)
            DispatchQueue.main.async { self?.connect(session, to: helper) }
        }
    }

    private func connect(_ session: Session, to helper: Peer?) {
        guard session === self.session else { helper?.close(); return } // The person already gave up.
        guard let helper else {
            send(["state": "idle", "problem": "failed"], from: session)
            return cancel()
        }
        session.helper = helper
        helper.receive({ [weak self] message in
            DispatchQueue.main.async {
                if message["state"] as? String == "preparing" { session.isPreparing = true }
                if message["state"] as? String == "listening" { self?.startedListening(session) }
                self?.send(message, from: session)
            }
        }, onClose: { [weak self] in
            DispatchQueue.main.async {
                self?.send(["state": "idle"], from: session)
                if session === self?.session { self?.session = nil }
            }
        })
    }

    /// The person may have allowed the microphone while another app was in front.
    private func startedListening(_ session: Session) {
        session.isListening = true
        // macOS gives the focus back to an app, and never to a panel over it.
        if !session.isPreparing, let panel = webView?.window as? NSPanel, panel.isVisible { panel.makeKey() }
        DispatchQueue.main.asyncAfter(deadline: .now() + Self.returnTime) { [weak self] in
            if self?.webView?.window?.isKeyWindow != true, session === self?.session { self?.finish() }
        }
    }

    private func send(_ message: [String: Any], from session: Session) {
        guard session === self.session else { return }
        let detail = message.merging(["id": session.id]) { $1 }
        webView?.callAsyncJavaScript("window.dispatchEvent(new CustomEvent('cubetrail:dictation', { detail }))", arguments: ["detail": detail], in: nil, in: .page)
    }

    // MARK: Helper

    private struct HelperFailure: Error {}

    private static func openHelper(language: String) throws -> Peer {
        let helper = try installHelper()
        // Beside the helper: a command of an agent could put its own socket in the temporary folder and read what was said.
        // The name is short because the whole path must fit in 103 bytes.
        let path = helper.deletingLastPathComponent().appendingPathComponent(String(UUID().uuidString.prefix(3))).path
        unlink(path)
        let listener = socket(AF_UNIX, SOCK_STREAM, 0)
        defer { close(listener); unlink(path) }
        guard Peer.withAddress(path, { Darwin.bind(listener, $0, $1) }) == 0, listen(listener, 1) == 0 else { throw HelperFailure() }

        let configuration = NSWorkspace.OpenConfiguration()
        configuration.arguments = [path, language]
        configuration.activates = false
        configuration.addsToRecentItems = false
        configuration.createsNewApplicationInstance = true
        // Opened by macOS and not by this app, or the permission would belong to CubeTrail and to its agents.
        NSWorkspace.shared.openApplication(at: helper, configuration: configuration)

        var waiting = pollfd(fd: listener, events: Int16(POLLIN), revents: 0)
        guard poll(&waiting, 1, connectionTimeout) == 1, let peer = Peer(socket: accept(listener, nil, nil), signedAs: Signer.dictation) else { throw HelperFailure() }
        return peer
    }

    /// Inside CubeTrail.app, macOS would take the helper for CubeTrail itself. So it runs from the data folder, which agents cannot change.
    private static func installHelper() throws -> URL {
        let files = FileManager.default
        let name = "CubeTrail Dictation.app"
        let original = Bundle.main.bundleURL.appendingPathComponent("Contents/Helpers/\(name)")
        let folder = try files.url(for: .applicationSupportDirectory, in: .userDomainMask, appropriateFor: nil, create: true).appendingPathComponent("CubeTrail/dictation")
        let installed = folder.appendingPathComponent(name)
        guard let source = readSource(original) else { throw HelperFailure() }
        if readSource(installed) == source { return installed }

        try files.createDirectory(at: folder, withIntermediateDirectories: true, attributes: [.posixPermissions: 0o700])
        let copy = folder.appendingPathComponent("\(UUID().uuidString).app")
        defer { try? files.removeItem(at: copy) }
        try files.copyItem(at: original, to: copy)
        // The person already allowed CubeTrail, and this is a part of it.
        for file in [copy.path] + (files.subpaths(atPath: copy.path) ?? []).map({ "\(copy.path)/\($0)" }) { removexattr(file, "com.apple.quarantine", XATTR_NOFOLLOW) }
        if files.fileExists(atPath: installed.path) { try files.removeItem(at: installed) }
        try files.moveItem(at: copy, to: installed)
        return installed
    }

    private static func readSource(_ app: URL) -> String? {
        NSDictionary(contentsOf: app.appendingPathComponent("Contents/Info.plist"))?[sourceKey] as? String
    }
}
