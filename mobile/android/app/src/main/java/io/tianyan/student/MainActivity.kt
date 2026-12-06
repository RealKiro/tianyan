package io.tianyan.student

import android.app.Activity
import android.os.Bundle
import android.graphics.Color
import android.view.Gravity
import android.view.View
import android.widget.*
import org.json.JSONObject
import java.io.BufferedOutputStream
import java.net.Socket
import java.nio.ByteBuffer
import java.util.concurrent.Executors

class MainActivity : Activity() {
    private val io = Executors.newSingleThreadExecutor()
    private var socket: Socket? = null
    private var output: BufferedOutputStream? = null
    private lateinit var status: TextView
    private lateinit var teacher: EditText
    private lateinit var name: EditText

    override fun onCreate(state: Bundle?) { super.onCreate(state); setContentView(buildUi()) }

    private fun buildUi(): View {
        val root = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(18, 10, 18, 10)
            setBackgroundColor(Color.rgb(233, 237, 242))
        }
        root.addView(TextView(this).apply {
            text = "TianYan Student"
            textSize = 18f
            setTextColor(Color.DKGRAY)
            gravity = Gravity.CENTER_VERTICAL
        }, LinearLayout.LayoutParams(-1, 48))
        val bar = LinearLayout(this).apply { setPadding(10, 8, 10, 8); setBackgroundColor(Color.WHITE) }
        teacher = EditText(this).apply { hint = "Teacher IP"; setSingleLine(); setText("192.168.1.10") }
        name = EditText(this).apply { hint = "Student name"; setSingleLine(); setText(android.os.Build.MODEL) }
        bar.addView(teacher, LinearLayout.LayoutParams(0, 48, 1f))
        bar.addView(name, LinearLayout.LayoutParams(0, 48, 1f))
        bar.addView(Button(this).apply { text = "Connect"; setOnClickListener { connect() } })
        root.addView(bar)
        status = TextView(this).apply { text = "Offline (teacher TCP 5555)"; setPadding(8, 8, 8, 8) }
        root.addView(status)
        val actions = LinearLayout(this).apply { gravity = Gravity.CENTER; setPadding(8, 8, 8, 8) }
        action(actions, "Raise hand") { send("raise", JSONObject().put("on", true)) }
        action(actions, "Message") { send("chat", JSONObject().put("text", "Tablet student message")) }
        action(actions, "Broadcast request") { send("broadcast_req", JSONObject()) }
        root.addView(actions)
        root.addView(TextView(this).apply { text = "The compact toolbar expands during interaction and retracts when idle."; setTextColor(Color.GRAY) })
        return root
    }

    private fun action(row: LinearLayout, label: String, click: () -> Unit) {
        row.addView(Button(this).apply { text = label; setOnClickListener { click() } })
    }
    private fun connect() {
        val host = teacher.text.toString().trim(); val student = name.text.toString().trim()
        status.text = "Connecting..."
        io.execute {
            try {
                socket = Socket(host, 5555); output = BufferedOutputStream(socket!!.getOutputStream())
                sendFrame(JSONObject().put("type", "hello").put("data", JSONObject().put("name", student).put("hostname", student).put("os", "android").put("width", 0).put("height", 0).put("version", "mobile")))
                runOnUiThread { status.text = "Connected to $host:5555" }
            } catch (e: Exception) { runOnUiThread { status.text = "Connection failed: ${e.message}" } }
        }
    }
    private fun send(type: String, data: JSONObject) { io.execute { try { sendFrame(JSONObject().put("type", type).put("data", data)) } catch (_: Exception) {} } }
    private fun sendFrame(message: JSONObject) { val bytes = message.toString().toByteArray(Charsets.UTF_8); val header = ByteBuffer.allocate(5).put(1).putInt(bytes.size).array(); synchronized(this) { output?.write(header); output?.write(bytes); output?.flush() } }
    override fun onDestroy() { socket?.close(); io.shutdownNow(); super.onDestroy() }
}
