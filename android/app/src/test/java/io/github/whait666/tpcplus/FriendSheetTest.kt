package io.github.whait666.tpcplus

import android.graphics.Bitmap
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.asAndroidBitmap
import androidx.compose.ui.test.captureToImage
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onRoot
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import io.github.whait666.tpcplus.ui.friend.FriendArt
import io.github.whait666.tpcplus.ui.friend.Mood
import io.github.whait666.tpcplus.ui.friend.Species
import io.github.whait666.tpcplus.ui.theme.Nunito
import io.github.whait666.tpcplus.ui.theme.TpcPlusTheme
import java.io.File
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode

/** The friends' character sheet, for reviewing the art: every mood, every species, and the font. */
@RunWith(RobolectricTestRunner::class)
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@Config(qualifiers = "w1000dp-h760dp-xhdpi")
class FriendSheetTest {
    @get:Rule
    val compose = createComposeRule()

    @Test
    fun sheet() {
        compose.setContent { TpcPlusTheme { Sheet() } }
        val bitmap = compose.onRoot().captureToImage().asAndroidBitmap()
        val dir = File("build/screenshots").apply { mkdirs() }
        File(dir, "friends.png").outputStream().use { bitmap.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    @Composable
    private fun Sheet() {
        Column(
            verticalArrangement = Arrangement.spacedBy(12.dp),
            modifier = Modifier
                .fillMaxSize()
                .background(Color(0xFFFFF8EE))
                .padding(20.dp),
        ) {
            Row(horizontalArrangement = Arrangement.spacedBy(16.dp)) {
                Mood.entries.forEach { mood -> Labelled(mood.name.lowercase()) { FriendArt(Species.FOX, mood, size = 170.dp) } }
            }
            Row(horizontalArrangement = Arrangement.spacedBy(16.dp)) {
                Species.entries.forEach { s -> Labelled(s.name.lowercase()) { FriendArt(s, Mood.HAPPY, size = 170.dp) } }
            }
            Row(horizontalArrangement = Arrangement.spacedBy(16.dp), verticalAlignment = Alignment.Bottom) {
                listOf(400, 700, 900).forEach { w ->
                    Text("Frações ç ã õ − ⌫ ▶ ✕ $w", fontFamily = Nunito, fontWeight = FontWeight(w), fontSize = 22.sp)
                }
            }
        }
    }

    @Composable
    private fun Labelled(label: String, content: @Composable () -> Unit) {
        Column(horizontalAlignment = Alignment.CenterHorizontally) {
            content()
            Text(label, fontSize = 14.sp)
        }
    }
}
