package io.github.whait666.tpcplus.data

/** Where the device token from pairing is kept. */
interface TokenStore {
    fun read(): String?

    fun write(token: String)

    fun clear()
}
