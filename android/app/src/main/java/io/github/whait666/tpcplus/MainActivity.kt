package io.github.whait666.tpcplus

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import io.github.whait666.tpcplus.ui.TpcPlusApp
import io.github.whait666.tpcplus.ui.theme.TpcPlusTheme

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        val container = (application as TpcPlusApplication).container
        setContent {
            TpcPlusTheme {
                TpcPlusApp(container)
            }
        }
    }
}
