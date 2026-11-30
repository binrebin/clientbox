package com.bytetale.glovebox.data

import java.net.URI

private val CODE = Regex("""[A-Za-z0-9]{6,16}""")

/**
 * Returns the shop code in a sticker URL (https://host/q/CODE) or an app link
 * (glovebox://q/CODE), or null for anything else. The code is only ever looked up in
 * the shop list; the scanned address is never opened.
 */
fun qrCodeFrom(link: String): String? {
    val uri = runCatching { URI(link.trim()) }.getOrNull() ?: return null
    val segments = uri.path.orEmpty().split('/').filter { it.isNotEmpty() }
    val code = when (uri.scheme?.lowercase()) {
        "glovebox" -> segments.singleOrNull().takeIf { uri.host == "q" }
        // http is accepted for stickers printed by a local test server.
        "https", "http" -> segments.getOrNull(1).takeIf { segments.size == 2 && segments[0] == "q" }
        else -> null
    }
    return code?.takeIf { CODE.matches(it) }?.lowercase()
}
