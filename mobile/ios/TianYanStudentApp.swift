import SwiftUI
import Network

@main
struct TianYanStudentApp: App { var body: some Scene { WindowGroup { ContentView() } } }

struct ContentView: View {
    @State private var teacherIP = "192.168.1.10"
    @State private var studentName = "iPad Student"
    @StateObject private var client = StudentClient()
    var body: some View {
        VStack(spacing: 16) {
            Text("TianYan Student").font(.title).bold()
            TextField("Teacher IP", text: $teacherIP).textFieldStyle(.roundedBorder)
            TextField("Student name", text: $studentName).textFieldStyle(.roundedBorder)
            Button("Connect") { client.connect(host: teacherIP, name: studentName) }
            Text(client.status).foregroundStyle(.secondary)
            HStack {
                Button("Raise hand") { client.send(type: "raise", data: ["on": true]) }
                Button("Message") { client.send(type: "chat", data: ["text": "iPad student message"]) }
                Button("Broadcast request") { client.send(type: "broadcast_req", data: [:]) }
            }
            Text("The toolbar expands during interaction and retracts when idle.").font(.footnote).foregroundStyle(.secondary)
        }.padding(24)
    }
}

final class StudentClient: ObservableObject {
    @Published var status = "Offline (teacher TCP 5555)"
    private var connection: NWConnection?
    func connect(host: String, name: String) {
        connection = NWConnection(host: NWEndpoint.Host(host), port: 5555, using: .tcp)
        connection?.stateUpdateHandler = { [weak self] state in
            DispatchQueue.main.async { self?.status = state == .ready ? "Connected to \(host):5555" : "Connection state: \(state)" }
            if state == .ready { self?.send(type: "hello", data: ["name": name, "hostname": name, "os": "ios", "width": 0, "height": 0, "version": "mobile"]) }
        }
        connection?.start(queue: .global())
    }
    func send(type: String, data: [String: Any]) {
        guard let connection, let body = try? JSONSerialization.data(withJSONObject: ["type": type, "data": data]) else { return }
        var frame = Data([1]); var length = UInt32(body.count).bigEndian
        withUnsafeBytes(of: &length) { frame.append(contentsOf: $0) }; frame.append(body)
        connection.send(content: frame, completion: .contentProcessed { _ in })
    }
}
