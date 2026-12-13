package com.nsvl.kary.ui

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicText
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.Article
import androidx.compose.material.icons.rounded.Home
import androidx.compose.material.icons.rounded.Settings
import androidx.compose.material.icons.rounded.Storage
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.key
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.scale
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.nsvl.kary.ui.theme.KaryColors
import com.nsvl.kary.ui.theme.KaryType
import kotlinx.coroutines.flow.map

private enum class KaryTab(val label: String) {
    Home("Главная"),
    Servers("Серверы"),
    Logs("Логи"),
    Settings("Настройки"),
}

@Composable
fun MainScreen(onToggleVpn: () -> Unit) {
    val running by VpnController.state.map { it.running }.collectAsState(initial = false)
    val activeNode by VpnController.state.map { it.activeNode }.collectAsState(initial = "Нет узла")
    var selected by remember { mutableIntStateOf(0) }

    Box(Modifier.fillMaxSize().background(KaryColors.Background)) {
        Column(Modifier.fillMaxSize()) {
            TopStatus(running = running, activeNode = activeNode)

            Box(Modifier.weight(1f).fillMaxWidth()) {
                key(selected) {
                    ScreenFade {
                        when (selected) {
                            0 -> HomeScreen(onToggle = onToggleVpn)
                            1 -> ServersScreen()
                            2 -> LogsScreen()
                            3 -> SettingsScreen()
                        }
                    }
                }
            }

            BottomTabs(selected = selected) { selected = it }
        }
    }
}

@Composable
private fun ScreenFade(content: @Composable () -> Unit) {
    val alpha = remember { Animatable(0f) }
    LaunchedEffect(Unit) {
        alpha.animateTo(1f, tween(180))
    }
    Box(Modifier.fillMaxSize().graphicsLayer { this.alpha = alpha.value }) {
        content()
    }
}

@Composable
private fun TopStatus(running: Boolean, activeNode: String) {
    Row(
        Modifier
            .fillMaxWidth()
            .padding(horizontal = 22.dp, vertical = 18.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        BasicText(
            text = "KARY",
            style = TextStyle(
                color = KaryColors.Text,
                fontSize = 18.sp,
                fontWeight = FontWeight.Light,
                letterSpacing = 6.sp,
            ),
        )
        Spacer(Modifier.weight(1f))
        val dot by animateColorAsState(
            targetValue = if (running) KaryColors.Accent else KaryColors.Muted,
            animationSpec = spring(stiffness = Spring.StiffnessMedium),
            label = "dot",
        )
        val dotScale = remember { Animatable(0.85f) }
        LaunchedEffect(running) {
            if (running) {
                dotScale.animateTo(
                    targetValue = 1.1f,
                    animationSpec = spring(dampingRatio = Spring.DampingRatioMediumBouncy),
                )
                while (true) {
                    dotScale.animateTo(0.92f, tween(1200))
                    dotScale.animateTo(1.1f, tween(1200))
                }
            } else {
                dotScale.animateTo(
                    targetValue = 0.85f,
                    animationSpec = spring(dampingRatio = Spring.DampingRatioMediumBouncy),
                )
            }
        }
        Row(
            Modifier
                .clip(RoundedCornerShape(99.dp))
                .background(KaryColors.SurfaceElevated)
                .padding(horizontal = 12.dp, vertical = 6.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Box(
                Modifier
                    .size(7.dp)
                    .graphicsLayer {
                        scaleX = dotScale.value
                        scaleY = dotScale.value
                    }
                    .background(dot, CircleShape),
            )
            Spacer(Modifier.width(8.dp))
            BasicText(
                text = activeNode,
                style = TextStyle(color = KaryColors.Muted, fontSize = KaryType.Caption),
            )
        }
    }
}

@Composable
private fun BottomTabs(selected: Int, onSelect: (Int) -> Unit) {
    val tabs = KaryTab.entries
    var widthPx by remember { mutableFloatStateOf(0f) }
    val density = LocalDensity.current
    val itemWidth = if (widthPx > 0f) with(density) { (widthPx / tabs.size).toDp() } else 0.dp
    val indicatorX = remember { Animatable(0f) }
    LaunchedEffect(selected, widthPx) {
        indicatorX.animateTo(
            targetValue = widthPx / tabs.size * selected,
            animationSpec = spring(dampingRatio = Spring.DampingRatioMediumBouncy, stiffness = Spring.StiffnessMedium),
        )
    }

    Box(
        Modifier
            .fillMaxWidth()
            .padding(horizontal = 20.dp, vertical = 20.dp)
            .height(66.dp)
            .clip(RoundedCornerShape(26.dp))
            .background(KaryColors.SurfaceElevated.copy(alpha = 0.86f))
            .onSizeChanged { widthPx = it.width.toFloat() },
    ) {
        Box(
            Modifier
                .graphicsLayer { translationX = indicatorX.value }
                .padding(5.dp)
                .width(itemWidth)
                .fillMaxHeight()
                .clip(RoundedCornerShape(21.dp))
                .background(Color.White),
        )
        Row(Modifier.fillMaxSize()) {
            tabs.forEachIndexed { index, tab ->
                val active = index == selected
                val iconColor by animateColorAsState(
                    targetValue = if (active) KaryColors.Background else KaryColors.Muted,
                    animationSpec = spring(stiffness = Spring.StiffnessMedium),
                    label = "tabColor",
                )
                val iconScale by animateFloatAsState(
                    targetValue = if (active) 1.12f else 1f,
                    animationSpec = spring(dampingRatio = Spring.DampingRatioMediumBouncy),
                    label = "tabScale",
                )
                Column(
                    Modifier
                        .weight(1f)
                        .fillMaxSize()
                        .clickable { onSelect(index) },
                    horizontalAlignment = Alignment.CenterHorizontally,
                    verticalArrangement = androidx.compose.foundation.layout.Arrangement.Center,
                ) {
                    val icon = when (tab) {
                        KaryTab.Home -> Icons.Rounded.Home
                        KaryTab.Servers -> Icons.Rounded.Storage
                        KaryTab.Logs -> Icons.AutoMirrored.Rounded.Article
                        KaryTab.Settings -> Icons.Rounded.Settings
                    }
                    androidx.compose.material.Icon(
                        imageVector = icon,
                        contentDescription = tab.label,
                        tint = iconColor,
                        modifier = Modifier.size(20.dp).scale(iconScale),
                    )
                    Spacer(Modifier.height(4.dp))
                    BasicText(
                        text = tab.label,
                        style = TextStyle(color = iconColor, fontSize = KaryType.Micro),
                    )
                }
            }
        }
    }
}
