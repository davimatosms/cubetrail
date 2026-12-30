// Turns speech into text for CubeTrail, on this Mac. It is a program of its own because every command
// of an agent inherits the permissions of CubeTrail, and none of them may hear the microphone.
// Usage: opened by CubeTrail with the path of a socket and a language, for one dictation.
import AVFoundation
import Speech

@available(macOS 26.0, *)
private final class Dictation: @unchecked Sendable {
    private let app: Peer
    private let engine = AVAudioEngine()
    private var analyzer: SpeechAnalyzer?
    private var input: AsyncStream<AnalyzerInput>.Continuation?
    private var format: AVAudioFormat?
    private var isCapturing = false
    private var isFinishing = false

    init(app: Peer) { self.app = app }

    /// Returns why it could not listen, or nil after the last words.
    @MainActor func run(language: String) async throws -> String? {
        guard let locale = await SpeechTranscriber.supportedLocale(equivalentTo: Locale(identifier: language)) else { return "unsupported" }
        guard AVCaptureDevice.default(for: .audio) != nil else { return "no-microphone" }
        guard await AVCaptureDevice.requestAccess(for: .audio) else { return "denied" }
        let transcriber = SpeechTranscriber(locale: locale, transcriptionOptions: [], reportingOptions: [.volatileResults, .fastResults], attributeOptions: [])
        if let download = try await AssetInventory.assetInstallationRequest(supporting: [transcriber]) {
            app.send(["state": "preparing"])
            try await download.downloadAndInstall()
        }
        format = await SpeechAnalyzer.bestAvailableAudioFormat(compatibleWith: [transcriber])
        let analyzer = SpeechAnalyzer(modules: [transcriber])
        self.analyzer = analyzer
        let (sequence, input) = AsyncStream<AnalyzerInput>.makeStream()
        self.input = input
        try await analyzer.start(inputSequence: sequence)
        guard try capture() else { return "no-microphone" }
        // Plugging in or removing a microphone stops the engine.
        NotificationCenter.default.addObserver(forName: .AVAudioEngineConfigurationChange, object: engine, queue: .main) { [weak self] _ in
            MainActor.assumeIsolated {
                guard let self, !self.isFinishing else { return }
                if (try? self.capture()) != true { self.finish() }
            }
        }
        app.send(["state": "listening"])

        var said = ""
        for try await result in transcriber.results {
            let text = String(result.text.characters)
            app.send(["text": (said + text).trimmingCharacters(in: .whitespacesAndNewlines)])
            if result.isFinal { said += text }
        }
        return nil
    }

    /// Stops listening and lets the last words arrive.
    @MainActor func finish() {
        guard !isFinishing else { return }
        isFinishing = true
        // Whatever macOS is doing, the microphone does not stay open. Away from the main queue, which it may be holding.
        DispatchQueue.global().asyncAfter(deadline: .now() + 3) { _exit(0) }
        guard isCapturing else { exit(0) } // Before that, touching the engine waits for the answer about the microphone.
        engine.stop()
        engine.inputNode.removeTap(onBus: 0)
        input?.finish()
        Task { try? await analyzer?.finalizeAndFinishThroughEndOfInput() }
    }

    private func capture() throws -> Bool {
        isCapturing = true
        engine.stop()
        engine.inputNode.removeTap(onBus: 0)
        let source = engine.inputNode.outputFormat(forBus: 0)
        guard source.channelCount > 0, source.sampleRate > 0, let format, let input, let converter = AVAudioConverter(from: source, to: format) else { return false }
        engine.inputNode.installTap(onBus: 0, bufferSize: 4096, format: source) { buffer, _ in
            let size = AVAudioFrameCount((Double(buffer.frameLength) * format.sampleRate / source.sampleRate).rounded(.up)) + 1
            guard let converted = AVAudioPCMBuffer(pcmFormat: format, frameCapacity: size) else { return }
            var isRead = false
            converter.convert(to: converted, error: nil) { _, status in
                status.pointee = isRead ? .noDataNow : .haveData
                defer { isRead = true }
                return isRead ? nil : buffer
            }
            if converted.frameLength > 0 { input.yield(AnalyzerInput(buffer: converted)) }
        }
        try engine.start()
        return true
    }
}

@available(macOS 26.0, *)
private func dictate(to path: String, language: String) {
    let connection = socket(AF_UNIX, SOCK_STREAM, 0)
    guard Peer.withAddress(path, { connect(connection, $0, $1) }) == 0, let app = Peer(socket: connection, signedAs: Signer.app) else { exit(1) }
    let dictation = Dictation(app: app)
    app.receive({ message in
        if message["finish"] != nil { DispatchQueue.main.async { dictation.finish() } }
    }, onClose: { exit(0) }) // Also when CubeTrail quits: nobody is left to read the text.
    Task { @MainActor in
        do {
            if let problem = try await dictation.run(language: language) { app.send(["problem": problem]) }
        } catch { app.send(["problem": "failed"]) }
        exit(0)
    }
}

// Without a window, macOS would slow this program down in the middle of a sentence.
private let activity = ProcessInfo.processInfo.beginActivity(options: .userInitiated, reason: "Dictation")
if #available(macOS 26.0, *), CommandLine.arguments.count == 3 {
    dictate(to: CommandLine.arguments[1], language: CommandLine.arguments[2])
    RunLoop.main.run()
}
