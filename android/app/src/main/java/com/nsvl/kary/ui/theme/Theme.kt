package com.nsvl.kary.ui.theme

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.sp

object KaryColors {
    val Background = Color(0xFF050506)
    val Surface = Color(0xFF0C0C10)
    val SurfaceElevated = Color(0xFF16161C)
    val Panel = Color(0xFF1C1C22)
    val Line = Color(0x1FFFFFFF)
    val Text = Color(0xFFF5F5F7)
    val Muted = Color(0xFF98989D)
    val Accent = Color(0xFF34C759)
    val Blue = Color(0xFF0A84FF)
    val Red = Color(0xFFFF453A)
    val Amber = Color(0xFFFF9F0A)
    val WhiteAlpha = Color(0x14FFFFFF)
}

object KaryType {
    val Hero = 48.sp
    val Title = 28.sp
    val Section = 17.sp
    val Body = 14.sp
    val Caption = 12.sp
    val Micro = 10.sp
}

@Composable
fun KARYTheme(content: @Composable () -> Unit) {
    Box(Modifier.fillMaxSize().background(KaryColors.Background)) {
        content()
    }
}
