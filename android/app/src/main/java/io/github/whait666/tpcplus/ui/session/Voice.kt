package io.github.whait666.tpcplus.ui.session

import android.content.Context
import android.speech.tts.TextToSpeech
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.platform.LocalContext
import io.github.whait666.tpcplus.data.api.AnswerResult
import java.util.Locale

/**
 * Reads explanations aloud with the tablet's own text-to-speech engine. It
 * is given the text of the explanation and nothing about her.
 */
class Voice(context: Context) {
    /** False until the engine is ready, and for good when it has no Portuguese. */
    var available by mutableStateOf(false)
        private set

    private var tts: TextToSpeech? = null

    init {
        tts = TextToSpeech(context.applicationContext) { status ->
            val engine = tts
            if (status == TextToSpeech.SUCCESS && engine != null) {
                available = engine.setLanguage(Locale.forLanguageTag("pt-PT")) >= TextToSpeech.LANG_AVAILABLE
                engine.setSpeechRate(0.9f) // she is working it out while she listens
            }
        }
    }

    fun speak(text: String) {
        tts?.speak(text, TextToSpeech.QUEUE_FLUSH, null, "explanation")
    }

    fun stop() {
        tts?.stop()
    }

    fun close() {
        tts?.shutdown()
        tts = null
    }
}

@Composable
fun rememberVoice(): Voice {
    val context = LocalContext.current
    val voice = remember { Voice(context) }
    DisposableEffect(voice) { onDispose { voice.close() } }
    return voice
}

/** The whole explanation, in the order it is on the screen. */
internal fun AnswerResult.spoken(): String =
    (listOfNotNull(message, hint) + steps.orEmpty()).joinToString(" ") { part ->
        val text = spokenMaths(part).trim()
        if (text.isEmpty() || text.last() in ".!?:") text else "$text."
    }

private val Denominators = mapOf(
    2 to "meio", 3 to "terço", 4 to "quarto", 5 to "quinto", 6 to "sexto",
    7 to "sétimo", 8 to "oitavo", 9 to "nono", 10 to "décimo", 100 to "centésimo",
)

private val Fraction = Regex("""(\d+)/(\d+)""")
private val MissingNumerator = Regex("""\?/(\d+)""")

/** Maths as it is said, not as it is written: an engine may read 5/8 as a date, and skip − and ×. */
internal fun spokenMaths(text: String): String = text
    .replace(' ', ' ')
    .replace(MissingNumerator) { "quanto sobre ${it.groupValues[1]}" }
    .replace(Fraction) { m ->
        val numerator = m.groupValues[1]
        val name = Denominators[m.groupValues[2].toInt()]
        when {
            name == null -> "$numerator ${m.groupValues[2]} avos"
            numerator == "1" -> "1 $name"
            else -> "$numerator ${name}s"
        }
    }
    .replace(" ? ", " quanto ")
    .replace(" × ", " vezes ")
    .replace(" ÷ ", " a dividir por ")
    .replace(" − ", " menos ")
    .replace(" + ", " mais ")
    .replace(" = ", " é igual a ")
