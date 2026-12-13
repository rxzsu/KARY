package com.nsvl.kary.ui

import androidx.compose.animation.core.Spring
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.spring
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicText
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.nsvl.kary.ui.theme.KaryColors
import com.nsvl.kary.ui.theme.KaryType

@Composable
fun SettingsScreen() {
    Column(Modifier.fillMaxSize().padding(horizontal = 20.dp)) {
        BasicText("Настройки", style = TextStyle(color = KaryColors.Text, fontSize = KaryType.Title, fontWeight = FontWeight.Light))
        Spacer(Modifier.height(18.dp))

        Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(KaryColors.Surface)) {
            SettingRow("TUN режим", "Системный VPN через Android VpnService", initial = true)
            SettingRow("Системный прокси", "Доступно только на Windows", initial = false, enabled = false)
            SettingRow("Kill switch", "Блокировать трафик при падении ядра", initial = false)
        }

        Spacer(Modifier.height(18.dp))

        Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(KaryColors.Surface)) {
            SettingRow("Автоподключение", "Подключаться при запуске", initial = false)
            SettingRow("Запуск в трее", "Не доступно на Android", initial = false, enabled = false)
        }

        Spacer(Modifier.height(18.dp))

        Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(KaryColors.Surface)) {
            InfoRow("Версия", "1.0.0-android")
            InfoRow("Ядро", "sing-box (не подключено)")
        }
    }
}

@Composable
private fun SettingRow(
    title: String,
    subtitle: String,
    initial: Boolean,
    enabled: Boolean = true,
) {
    var checked by remember { mutableStateOf(initial) }
    Row(
        Modifier
            .fillMaxWidth()
            .clickable(enabled = enabled) { checked = !checked }
            .padding(horizontal = 16.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(Modifier.weight(1f)) {
            BasicText(
                title,
                style = TextStyle(
                    color = if (enabled) KaryColors.Text else KaryColors.Muted,
                    fontSize = KaryType.Body,
                    fontWeight = FontWeight.Medium,
                ),
            )
            Spacer(Modifier.height(4.dp))
            BasicText(subtitle, style = TextStyle(color = KaryColors.Muted, fontSize = KaryType.Caption))
        }
        IosSwitch(checked = checked && enabled, enabled = enabled) { checked = !checked }
    }
}

@Composable
private fun InfoRow(label: String, value: String) {
    Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 12.dp)) {
        BasicText(label, style = TextStyle(color = KaryColors.Text, fontSize = KaryType.Body), modifier = Modifier.weight(1f))
        BasicText(value, style = TextStyle(color = KaryColors.Muted, fontSize = KaryType.Body))
    }
}

@Composable
private fun IosSwitch(
    checked: Boolean,
    enabled: Boolean,
    onCheckedChange: () -> Unit,
) {
    val track by animateColorAsState(
        targetValue = when {
            !enabled -> KaryColors.SurfaceElevated
            checked -> KaryColors.Accent
            else -> Color(0x33FFFFFF)
        },
        animationSpec = spring(stiffness = Spring.StiffnessMedium),
        label = "track",
    )
    val thumbOffset by animateDpAsState(
        targetValue = if (checked) 22.dp else 3.dp,
        animationSpec = spring(dampingRatio = Spring.DampingRatioMediumBouncy, stiffness = Spring.StiffnessMedium),
        label = "thumb",
    )
    Box(
        Modifier
            .size(width = 48.dp, height = 28.dp)
            .clip(RoundedCornerShape(99.dp))
            .background(track)
            .clickable(enabled = enabled, onClick = onCheckedChange),
    ) {
        Box(
            Modifier
                .padding(start = thumbOffset, top = 3.dp)
                .size(22.dp)
                .clip(CircleShape)
                .background(if (enabled) Color.White else KaryColors.Muted),
        )
    }
}
