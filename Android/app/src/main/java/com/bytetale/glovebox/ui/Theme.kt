package com.bytetale.glovebox.ui

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color

// Values from WebFrontend/ui/theme.css.
private val Indigo200 = Color(0xFFB9C3E6)
private val Indigo700 = Color(0xFF29348F)
private val Indigo950 = Color(0xFF13103A)
private val Plum300 = Color(0xFFD8B0D2)
private val Plum700 = Color(0xFF7A3F88)

private val Light = lightColorScheme(primary = Indigo700, secondary = Plum700)
private val Dark = darkColorScheme(
    primary = Indigo200,
    onPrimary = Indigo950,
    secondary = Plum300,
    background = Indigo950,
    surface = Indigo950,
)

@Composable
fun GloveBoxTheme(content: @Composable () -> Unit) {
    MaterialTheme(colorScheme = if (isSystemInDarkTheme()) Dark else Light, content = content)
}
