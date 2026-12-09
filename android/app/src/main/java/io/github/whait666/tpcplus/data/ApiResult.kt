package io.github.whait666.tpcplus.data

/** The outcome of a call to the server, with a message ready for the child. */
sealed interface ApiResult<out T> {
    data class Success<T>(val value: T) : ApiResult<T>

    data class Failure(val message: String, val kind: Kind) : ApiResult<Nothing>

    enum class Kind {
        /** No connection, or the server did not answer in time. */
        Offline,

        /** The server refused the device token or the pairing code. */
        Unauthorized,

        /** The exercise's generator version is gone (410): retrying cannot help. */
        Gone,

        /** Any other error the server reported. */
        Server,
    }
}
