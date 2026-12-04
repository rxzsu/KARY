package com.nsvl.kary

import android.annotation.SuppressLint
import android.app.Activity
import android.content.Intent
import android.net.VpnService
import android.os.Bundle
import android.webkit.JavascriptInterface
import android.webkit.WebChromeClient
import android.webkit.WebView
import android.webkit.WebViewClient
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import org.json.JSONObject

class MainActivity : AppCompatActivity() {

    private lateinit var webView: WebView
    private var pendingStart = false

    private val vpnLauncher = registerForActivityResult(
        ActivityResultContracts.StartActivityForResult()
    ) { result ->
        if (result.resultCode == Activity.RESULT_OK && pendingStart) {
            pendingStart = false
            startVpnService()
        }
    }

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        webView = WebView(this).apply {
            settings.javaScriptEnabled = true
            settings.domStorageEnabled = true
            settings.allowFileAccess = true
            webViewClient = WebViewClient()
            webChromeClient = WebChromeClient()
            addJavascriptInterface(KaryBridge(), "KaryAndroid")
            loadUrl("file:///android_asset/index.html")
        }
        setContentView(webView)
    }

    private fun startVpnService() {
        val intent = Intent(this, KaryVpnService::class.java).apply {
            action = KaryVpnService.ACTION_START
        }
        startForegroundService(intent)
        emitState(running = true)
    }

    private fun stopVpnService() {
        val intent = Intent(this, KaryVpnService::class.java).apply {
            action = KaryVpnService.ACTION_STOP
        }
        startService(intent)
        emitState(running = false)
    }

    private fun emitState(running: Boolean) {
        val json = JSONObject().put("running", running).toString()
        runOnUiThread {
            webView.evaluateJavascript("window.dispatchEvent(new CustomEvent('kary:state', { detail: $json }))", null)
        }
    }

    inner class KaryBridge {
        @JavascriptInterface
        fun toggle() {
            runOnUiThread {
                if (KaryVpnService.isRunning) {
                    stopVpnService()
                } else {
                    val prep = VpnService.prepare(this@MainActivity)
                    if (prep != null) {
                        pendingStart = true
                        vpnLauncher.launch(prep)
                    } else {
                        startVpnService()
                    }
                }
            }
        }

        @JavascriptInterface
        fun getVersion(): String = "2026.12.03-android"
    }
}
