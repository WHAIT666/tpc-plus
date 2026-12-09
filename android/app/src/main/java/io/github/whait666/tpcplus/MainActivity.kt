package io.github.whait666.tpcplus

import android.graphics.Color
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import io.github.whait666.tpcplus.ui.TpcPlusApp
import io.github.whait666.tpcplus.ui.theme.TpcPlusTheme

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        // The app is always light, so the status bar icons are always dark,
        // even when the tablet is in dark mode.
        val light = SystemBarStyle.light(Color.TRANSPARENT, Color.TRANSPARENT)
        enableEdgeToEdge(statusBarStyle = light, navigationBarStyle = light)
        val container = (application as TpcPlusApplication).container
        setContent {
            TpcPlusTheme {
                TpcPlusApp(container)
            }
        }
    }
}
