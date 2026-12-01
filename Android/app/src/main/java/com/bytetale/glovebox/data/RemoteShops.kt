package com.bytetale.glovebox.data

import java.net.HttpURLConnection
import java.net.URL
import org.json.JSONObject

private const val TIMEOUT_MS = 8_000

/** Shops already read from catalog-api. */
class LoadedShopRepository(private val shops: List<Shop>) : ShopRepository {
    override val isSample = false

    override fun byQrCode(code: String) = shops.find { it.qrCode == code.lowercase() }

    override fun list(from: GeoPoint?): List<Shop> =
        if (from == null) shops.sortedBy { it.name }
        else shops.sortedBy { distanceKm(from, GeoPoint(it.lat, it.lng)) }
}

/** Reads the reply of GET /v1/shops. Throws on anything unexpected. */
fun parseShops(body: String): List<Shop> {
    val array = JSONObject(body).getJSONArray("shops")
    return List(array.length()) { i ->
        val s = array.getJSONObject(i)
        Shop(
            slug = s.getString("slug"),
            qrCode = s.getString("qrCode"),
            name = s.getString("name"),
            category = s.getString("category"),
            locality = s.getString("locality"),
            lat = s.getDouble("lat"),
            lng = s.getDouble("lng"),
            phone = if (s.isNull("phone")) null else s.getString("phone"),
            rating = if (s.isNull("rating")) null else s.getDouble("rating"),
            votes = s.getInt("votes"),
            sample = s.getBoolean("sample"),
        )
    }
}

/** Blocking: call it off the main thread. */
fun fetchShops(baseUrl: String): ShopRepository {
    val connection = URL("${baseUrl.trimEnd('/')}/v1/shops").openConnection() as HttpURLConnection
    return try {
        connection.connectTimeout = TIMEOUT_MS
        connection.readTimeout = TIMEOUT_MS
        check(connection.responseCode == 200) { "catalog answered ${connection.responseCode}" }
        LoadedShopRepository(parseShops(connection.inputStream.bufferedReader().use { it.readText() }))
    } finally {
        connection.disconnect()
    }
}
