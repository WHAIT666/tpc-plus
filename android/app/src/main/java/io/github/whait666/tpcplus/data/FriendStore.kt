package io.github.whait666.tpcplus.data

import android.content.Context
import io.github.whait666.tpcplus.ui.friend.Species

/** The friend she chose and the name she gave it. */
data class Friend(val species: Species, val name: String)

/**
 * Keeps her friend on this tablet only: never sent to the server, never
 * logged. She may type her own name, so it is treated like private data.
 */
interface FriendStore {
    fun read(): Friend?

    fun write(friend: Friend)
}

class PrefsFriendStore(context: Context) : FriendStore {
    private val prefs = context.getSharedPreferences("friend", Context.MODE_PRIVATE)

    override fun read(): Friend? {
        val species = prefs.getString(KEY_SPECIES, null)?.let { s -> Species.entries.firstOrNull { it.name == s } } ?: return null
        val name = prefs.getString(KEY_NAME, null)?.takeIf { it.isNotBlank() } ?: return null
        return Friend(species, name)
    }

    override fun write(friend: Friend) {
        prefs.edit().putString(KEY_SPECIES, friend.species.name).putString(KEY_NAME, friend.name.trim()).apply()
    }

    private companion object {
        const val KEY_SPECIES = "species"
        const val KEY_NAME = "name"
    }
}

/** A name she can use: trimmed, not empty, at most [MAX_NAME] characters. */
fun cleanFriendName(raw: String): String? = raw.trim().take(MAX_NAME).takeIf { it.isNotEmpty() }

const val MAX_NAME = 16
