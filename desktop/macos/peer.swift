// The private line between CubeTrail and its dictation helper: JSON, one message per line.
import Foundation
import Security

enum Signer {
    static let app = "io.github.davimatosms.cubetrail"
    static let dictation = "io.github.davimatosms.cubetrail.dictation"
}

final class Peer {
    private let handle: FileHandle

    /// Nil when the program on the other side is not the expected one.
    /// shortcut: without a Developer ID the signature proves only a name, which a command outside the sandbox could copy.
    /// Commands in the sandbox cannot reach the socket nor open the helper. Require the team here with the first Developer ID.
    init?(socket: Int32, signedAs identifier: String) {
        handle = FileHandle(fileDescriptor: socket, closeOnDealloc: true)
        guard Self.isSigned(socket, as: identifier) else { return nil }
        var on: Int32 = 1 // Writing to a side that has closed must not end the program.
        setsockopt(socket, SOL_SOCKET, SO_NOSIGPIPE, &on, socklen_t(MemoryLayout<Int32>.size))
    }

    func send(_ message: [String: Any]) {
        guard let data = try? JSONSerialization.data(withJSONObject: message) else { return }
        try? handle.write(contentsOf: data + Data("\n".utf8))
    }

    /// Reads on a thread of its own until the other side closes.
    func receive(_ onMessage: @escaping ([String: Any]) -> Void, onClose: @escaping () -> Void) {
        Thread.detachNewThread { [handle] in
            var pending = Data()
            var chunk = [UInt8](repeating: 0, count: 65_536)
            while true {
                // Not `handle.read(upToCount:)`, which holds the messages until it has that many bytes.
                let count = read(handle.fileDescriptor, &chunk, chunk.count)
                if count < 0, errno == EINTR { continue }
                guard count > 0 else { break }
                pending += chunk[..<count]
                while let end = pending.firstIndex(of: 10) {
                    if let message = try? JSONSerialization.jsonObject(with: pending[..<end]) as? [String: Any] { onMessage(message) }
                    pending = Data(pending[(end + 1)...])
                }
            }
            onClose()
        }
    }

    func close() { shutdown(handle.fileDescriptor, SHUT_RDWR) }

    // MARK: Socket

    /// Gives the address to `use`. Nil when the path does not fit in one.
    static func withAddress<T>(_ path: String, _ use: (UnsafePointer<sockaddr>, socklen_t) -> T) -> T? {
        var address = sockaddr_un()
        address.sun_family = sa_family_t(AF_UNIX)
        let bytes = path.utf8CString
        guard bytes.count <= MemoryLayout.size(ofValue: address.sun_path) else { return nil }
        withUnsafeMutableBytes(of: &address.sun_path) { target in bytes.withUnsafeBytes { target.copyMemory(from: $0) } }
        return withUnsafePointer(to: &address) { $0.withMemoryRebound(to: sockaddr.self, capacity: 1) { use($0, socklen_t(MemoryLayout<sockaddr_un>.size)) } }
    }

    private static func isSigned(_ socket: Int32, as identifier: String) -> Bool {
        var token = audit_token_t()
        var size = socklen_t(MemoryLayout<audit_token_t>.size)
        guard getsockopt(socket, SOL_LOCAL, LOCAL_PEERTOKEN, &token, &size) == 0 else { return false }
        let attributes = [kSecGuestAttributeAudit: Data(bytes: &token, count: Int(size))] as CFDictionary
        var code: SecCode?
        var requirement: SecRequirement?
        guard SecCodeCopyGuestWithAttributes(nil, attributes, [], &code) == errSecSuccess, let code,
              SecRequirementCreateWithString("identifier \"\(identifier)\"" as CFString, [], &requirement) == errSecSuccess else { return false }
        return SecCodeCheckValidity(code, [], requirement) == errSecSuccess
    }
}
