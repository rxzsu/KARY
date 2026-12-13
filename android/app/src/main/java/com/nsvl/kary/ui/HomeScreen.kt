package com.nsvl.kary.ui

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.Spring
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicText
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.scale
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.nsvl.kary.ui.theme.KaryColors
import com.nsvl.kary.ui.theme.KaryType
import kotlinx.coroutines.delay

@Composable
fun HomeScreen(onToggle: () -> Unit) {
    val state by VpnController.state.collectAsState()

    Column(
        Modifier
            .fillMaxSize()
            .padding(horizontal = 24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        ModeSegment()

        Spacer(Modifier.height(28.dp))

        Orb(running = state.running)

        Spacer(Modifier.height(24.dp))

        ConnectButton(running = state.running) { onToggle() }

        Spacer(Modifier.height(34.dp))

        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceEvenly) {
            Metric("Приём", "0 Б/с")
            Metric("Отдача", "0 Б/с")
            SessionMetric(startedAt = state.startedAt, running = state.running)
        }

        Spacer(Modifier.height(28.dp))

        NetCheckCard()
    }
}

@Composable
private fun ModeSegment() {
    var selected by remember { mutableIntStateOf(0) }
    val labels = listOf("Прокси", "TUN")
    Row(
        Modifier
            .clip(RoundedCornerShape(99.dp))
            .background(KaryColors.SurfaceElevated)
            .padding(4.dp),
    ) {
        labels.forEachIndexed { index, label ->
            val active = index == selected
            val bg by animateColorAsState(
                targetValue = if (active) Color.White else Color.Transparent,
                animationSpec = spring(stiffness = Spring.StiffnessMedium),
                label = "modeBg",
            )
            val fg by animateColorAsState(
                targetValue = if (active) KaryColors.Background else KaryColors.Muted,
                animationSpec = spring(stiffness = Spring.StiffnessMedium),
                label = "modeFg",
            )
            Box(
                Modifier
                    .clip(RoundedCornerShape(99.dp))
                    .background(bg)
                    .clickable { selected = index }
                    .padding(horizontal = 22.dp, vertical = 8.dp),
            ) {
                BasicText(label, style = TextStyle(color = fg, fontSize = KaryType.Caption, fontWeight = FontWeight.Medium))
            }
        }
    }
}

@Composable
private fun Orb(running: Boolean) {
    val glow = if (running) KaryColors.Accent.copy(alpha = 0.28f) else KaryColors.Blue.copy(alpha = 0.14f)
    val breathing = remember { Animatable(0.98f) }
    LaunchedEffect(running) {
        if (running) {
            breathing.animateTo(
                targetValue = 1.05f,
                animationSpec = spring(dampingRatio = Spring.DampingRatioMediumBouncy, stiffness = Spring.StiffnessLow),
            )
            while (true) {
                breathing.animateTo(0.99f, tween(1600))
                breathing.animateTo(1.05f, tween(1600))
            }
        } else {
            breathing.animateTo(
                targetValue = 0.98f,
                animationSpec = spring(dampingRatio = Spring.DampingRatioMediumBouncy, stiffness = Spring.StiffnessLow),
            )
        }
    }
    Box(Modifier.size(208.dp), contentAlignment = Alignment.Center) {
        Box(
            Modifier
                .matchParentSize()
                .scale(1.28f)
                .background(Brush.radialGradient(listOf(glow, Color.Transparent)), CircleShape),
        )
        Box(
            Modifier
                .size(184.dp)
                .clip(CircleShape)
                .border(BorderStroke(1.dp, Color.White.copy(alpha = 0.16f)), CircleShape),
        )
        Box(
            Modifier
                .size(160.dp)
                .graphicsLayer {
                    scaleX = breathing.value
                    scaleY = breathing.value
                }
                .clip(CircleShape)
                .background(
                    Brush.linearGradient(
                        listOf(
                            if (running) Color(0xFFB8FFD0) else Color(0xFFD8DEEA),
                            if (running) Color(0xFF1FAE5A) else Color(0xFF4A5568),
                        ),
                    ),
                ),
        )
    }
}

@Composable
private fun ConnectButton(running: Boolean, onClick: () -> Unit) {
    var pressed by remember { mutableStateOf(false) }
    val scale by animateFloatAsState(
        targetValue = if (pressed) 0.96f else 1f,
        animationSpec = spring(dampingRatio = Spring.DampingRatioMediumBouncy, stiffness = Spring.StiffnessMedium),
        label = "connectScale",
    )
    val bg by animateColorAsState(
        targetValue = if (running) KaryColors.SurfaceElevated else Color.White,
        animationSpec = spring(stiffness = Spring.StiffnessMedium),
        label = "connectBg",
    )
    val fg by animateColorAsState(
        targetValue = if (running) KaryColors.Text else KaryColors.Background,
        animationSpec = spring(stiffness = Spring.StiffnessMedium),
        label = "connectFg",
    )
    Box(
        Modifier
            .width(224.dp)
            .height(54.dp)
            .scale(scale)
            .clip(RoundedCornerShape(27.dp))
            .background(bg)
            .pointerInput(Unit) {
                detectTapGestures(
                    onPress = {
                        pressed = true
                        tryAwaitRelease()
                        pressed = false
                    },
                    onTap = { onClick() },
                )
            },
        contentAlignment = Alignment.Center,
    ) {
        BasicText(
            text = if (running) "Отключить" else "Подключить",
            style = TextStyle(color = fg, fontSize = KaryType.Body, fontWeight = FontWeight.SemiBold),
        )
    }
}

@Composable
private fun SessionMetric(startedAt: Long, running: Boolean) {
    val now by produceState(initialValue = System.currentTimeMillis(), startedAt, running) {
        while (true) {
            delay(1000)
            value = System.currentTimeMillis()
        }
    }
    val seconds = if (running && startedAt > 0) (now / 1000 - startedAt).coerceAtLeast(0) else 0
    Metric("Сессия", formatUptime(seconds))
}

@Composable
private fun Metric(label: String, value: String) {
    Column(horizontalAlignment = Alignment.CenterHorizontally) {
        BasicText(label, style = TextStyle(color = KaryColors.Muted, fontSize = KaryType.Caption))
        Spacer(Modifier.height(6.dp))
        BasicText(value, style = TextStyle(color = KaryColors.Text, fontSize = KaryType.Section, fontWeight = FontWeight.Medium))
    }
}

@Composable
private fun NetCheckCard() {
    Row(
        Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(18.dp))
            .background(KaryColors.Surface)
            .clickable { }
            .padding(horizontal = 16.dp, vertical = 16.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(Modifier.weight(1f)) {
            BasicText("Проверка IP и скорости", style = TextStyle(color = KaryColors.Text, fontSize = KaryType.Body))
            Spacer(Modifier.height(4.dp))
            BasicText("ipwho.is · Cloudflare", style = TextStyle(color = KaryColors.Muted, fontSize = KaryType.Caption))
        }
        BasicText("›", style = TextStyle(color = KaryColors.Muted, fontSize = 24.sp))
    }
}

private fun formatUptime(seconds: Long): String {
    val h = seconds / 3600
    val m = (seconds % 3600) / 60
    val s = seconds % 60
    return "%02d:%02d:%02d".format(h, m, s)
}
