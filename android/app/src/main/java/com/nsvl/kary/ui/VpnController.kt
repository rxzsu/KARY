package com.nsvl.kary.ui

import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow

data class UiLog(
    val level: String,
    val message: String,
    val time: Long = System.currentTimeMillis(),
)

data class VpnUiState(
    val running: Boolean = false,
    val starting: Boolean = false,
    val startedAt: Long = 0L,
    val activeNode: String = "Нет узла",
    val networkStatus: String = "unknown",
    val logs: List<UiLog> = emptyList(),
)

object VpnController {
    private const val MAX_LOGS = 400

    private val _state = MutableStateFlow(VpnUiState())
    val state: StateFlow<VpnUiState> = _state.asStateFlow()

    fun setStarting(starting: Boolean) {
        _state.value = _state.value.copy(starting = starting)
    }

    fun setRunning(running: Boolean) {
        _state.value = _state.value.copy(
            running = running,
            starting = false,
            startedAt = if (running) System.currentTimeMillis() / 1000 else 0L,
            networkStatus = if (running) "online" else "unknown",
        )
        addLog("info", if (running) "VPN подключён" else "VPN отключён")
    }

    fun setActiveNode(node: String) {
        _state.value = _state.value.copy(activeNode = node.ifBlank { "Нет узла" })
    }

    fun addLog(level: String, message: String) {
        val next = _state.value.logs + UiLog(level, message)
        _state.value = _state.value.copy(logs = if (next.size > MAX_LOGS) next.takeLast(MAX_LOGS) else next)
    }

    fun clearLogs() {
        _state.value = _state.value.copy(logs = emptyList())
    }
}
