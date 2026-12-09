package io.github.whait666.tpcplus.ui.friend

import androidx.annotation.StringRes
import io.github.whait666.tpcplus.R

/** How a friend is presented in the chooser: its kind, its personality and names to pick from. */
data class FriendInfo(
    val species: Species,
    @StringRes val kind: Int,
    @StringRes val personality: Int,
    val suggestedNames: List<String>,
)

val FriendCatalog = listOf(
    FriendInfo(Species.FOX, R.string.friend_fox, R.string.friend_fox_about, listOf("Faísca", "Canela", "Ruiva")),
    FriendInfo(Species.PANDA, R.string.friend_panda, R.string.friend_panda_about, listOf("Bambu", "Nuvem", "Tofu")),
    FriendInfo(Species.AXOLOTL, R.string.friend_axolotl, R.string.friend_axolotl_about, listOf("Mochi", "Bolinha", "Rosinha")),
    FriendInfo(Species.PENGUIN, R.string.friend_penguin, R.string.friend_penguin_about, listOf("Pingo", "Floco", "Gelado")),
)

fun infoOf(species: Species): FriendInfo = FriendCatalog.first { it.species == species }
