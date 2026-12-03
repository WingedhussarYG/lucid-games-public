package games.lucidpublic.launcher

import android.content.Intent
import android.net.Uri
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel

class MainActivity : FlutterActivity() {
    private var languageChannel: MethodChannel? = null
    private fun languageHint(uri: Uri?): String? {
        if (uri?.scheme != "lucidpublicgames" || uri.host != "language") return null
        return uri.getQueryParameter("lang")?.takeIf { it in setOf("ko","en","es","ja","zh","de","fr") }
    }
    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        languageHint(intent.data)?.let { languageChannel?.invokeMethod("language", it) }
    }
    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        languageChannel = MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "games.lucidpublic.launcher/language")
        languageChannel?.setMethodCallHandler { call, result ->
            when (call.method) {
                "initial" -> result.success(languageHint(intent?.data))
                "downloadLanguage" -> {
                    val entry = runCatching { assets.open("lucid-download-language.txt").bufferedReader().use { it.readLine() } }.getOrNull()
                    result.success(entry?.takeIf { it in setOf("ko","en","es","ja","zh","de","fr") })
                }
                else -> result.notImplemented()
            }
        }
    }
}
