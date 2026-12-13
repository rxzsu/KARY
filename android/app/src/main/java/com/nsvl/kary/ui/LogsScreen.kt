package com.nsvl.kary.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicText
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.unit.dp
import com.nsvl.kary.ui.theme.KaryColors
import com.nsvl.kary.ui.theme.KaryType
import kotlinx.coroutines.flow.map

@Composable
fun LogsScreen() {
    val logs by VpnController.state.map { it.logs }.collectAsState(initial = emptyList())
    val listState = rememberLazyListState()
    LaunchedEffect(logs.size) {
        if (logs.isNotEmpty()) listState.animateScrollToItem(0)
    }

    Column(Modifier.fillMaxSize().padding(horizontal = 20.dp)) {
        BasicText(
            "Логи ядра · ${logs.size}",
            style = TextStyle(color = KaryColors.Muted, fontSize = KaryType.Caption),
        )
        Spacer(Modifier.height(12.dp))
        Box(
            Modifier
                .fillMaxSize()
                .clip(RoundedCornerShape(18.dp))
                .background(KaryColors.Surface),
        ) {
            if (logs.isEmpty()) {
                Box(Modifier.fillMaxSize(), contentAlignment = androidx.compose.ui.Alignment.Center) {
                    BasicText("Пока тихо", style = TextStyle(color = KaryColors.Muted, fontSize = KaryType.Caption))
                }
            } else {
                LazyColumn(state = listState, modifier = Modifier.fillMaxSize().padding(12.dp)) {
                    items(logs.asReversed(), key = { it.time.toString() + it.message }) { log ->
                        Row(Modifier.fillMaxWidth().padding(vertical = 3.dp)) {
                            BasicText(
                                levelLabel(log.level),
                                style = TextStyle(color = levelColor(log.level), fontSize = KaryType.Caption, fontFamily = FontFamily.Monospace),
                            )
                            Spacer(Modifier.width(10.dp))
                            BasicText(
                                log.message,
                                style = TextStyle(color = KaryColors.Text.copy(alpha = 0.82f), fontSize = KaryType.Caption, fontFamily = FontFamily.Monospace),
                            )
                        }
                    }
                }
            }
        }
    }
}

private fun levelLabel(level: String) = when (level) {
    "error" -> "ERR"
    "warn" -> "WRN"
    "debug" -> "DBG"
    else -> "INF"
}

private fun levelColor(level: String): Color = when (level) {
    "error" -> KaryColors.Red
    "warn" -> KaryColors.Amber
    "debug" -> KaryColors.Muted
    else -> KaryColors.Accent
}
