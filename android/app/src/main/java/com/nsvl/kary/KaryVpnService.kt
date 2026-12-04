package com.nsvl.kary

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.content.Intent
import android.net.VpnService
import android.os.ParcelFileDescriptor

class KaryVpnService : VpnService() {

    companion object {
        const val ACTION_START = "com.nsvl.kary.START"
        const val ACTION_STOP = "com.nsvl.kary.STOP"
        private const val CHANNEL_ID = "kary_vpn"
        @Volatile
        var isRunning = false
    }

    private var tunInterface: ParcelFileDescriptor? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        when (intent?.action) {
            ACTION_START -> startVpn()
            ACTION_STOP -> stopVpn()
        }
        return START_STICKY
    }

    private fun startVpn() {
        if (isRunning) return
        createNotificationChannel()
        val notif = Notification.Builder(this, CHANNEL_ID)
            .setContentTitle("KARY")
            .setContentText("VPN активен")
            .setSmallIcon(android.R.drawable.ic_lock_lock)
            .build()
        startForeground(1, notif)

        val builder = Builder()
            .setSession("KARY")
            .addAddress("172.19.0.1", 30)
            .addRoute("0.0.0.0", 0)
            .addDnsServer("1.1.1.1")
            .setMtu(1500)

        tunInterface = builder.establish()
        // TODO: передать tunInterface.fd в libbox (sing-box) после добавления libbox.aar в app/libs/
        isRunning = true
    }

    private fun stopVpn() {
        isRunning = false
        runCatching { tunInterface?.close() }
        tunInterface = null
        stopForeground(STOP_FOREGROUND_REMOVE)
        stopSelf()
    }

    private fun createNotificationChannel() {
        val mgr = getSystemService(NotificationManager::class.java)
        val ch = NotificationChannel(CHANNEL_ID, "KARY VPN", NotificationManager.IMPORTANCE_LOW)
        mgr.createNotificationChannel(ch)
    }

    override fun onDestroy() {
        stopVpn()
        super.onDestroy()
    }
}
