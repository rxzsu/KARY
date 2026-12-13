package com.nsvl.kary

import android.app.Activity
import android.content.Intent
import android.net.VpnService
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.result.contract.ActivityResultContracts
import com.nsvl.kary.ui.MainScreen
import com.nsvl.kary.ui.VpnController
import com.nsvl.kary.ui.theme.KARYTheme

class MainActivity : ComponentActivity() {

    private var pendingStart = false

    private val vpnLauncher = registerForActivityResult(
        ActivityResultContracts.StartActivityForResult(),
    ) { result ->
        if (result.resultCode == Activity.RESULT_OK && pendingStart) {
            pendingStart = false
            startVpnService()
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent {
            KARYTheme {
                MainScreen(onToggleVpn = { toggleVpn() })
            }
        }
    }

    private fun toggleVpn() {
        if (VpnController.state.value.running) {
            stopVpnService()
            return
        }
        val prepare = VpnService.prepare(this)
        if (prepare != null) {
            pendingStart = true
            vpnLauncher.launch(prepare)
        } else {
            startVpnService()
        }
    }

    private fun startVpnService() {
        VpnController.setStarting(true)
        VpnController.addLog("info", "Запрос разрешения VpnService")
        startForegroundService(Intent(this, KaryVpnService::class.java).setAction(KaryVpnService.ACTION_START))
    }

    private fun stopVpnService() {
        startService(Intent(this, KaryVpnService::class.java).setAction(KaryVpnService.ACTION_STOP))
    }
}
