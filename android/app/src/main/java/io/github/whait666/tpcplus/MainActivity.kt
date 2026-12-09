package io.github.whait666.tpcplus

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import io.github.whait666.tpcplus.ui.WelcomeScreen
import io.github.whait666.tpcplus.ui.theme.TpcPlusTheme

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        setContent {
            TpcPlusTheme {
                WelcomeScreen()
            }
        }
    }
}
