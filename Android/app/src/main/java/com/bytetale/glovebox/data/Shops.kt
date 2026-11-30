package com.bytetale.glovebox.data

import kotlin.math.asin
import kotlin.math.cos
import kotlin.math.pow
import kotlin.math.sin
import kotlin.math.sqrt

/** Mirrors the Shop type in WebFrontend/catalog/lib/shops.ts. */
data class Shop(
    val slug: String,
    val qrCode: String,
    val name: String,
    val category: String,
    val locality: String,
    val lat: Double,
    val lng: Double,
    val phone: String?,
    /** Null until enough different callers have given an opinion. */
    val rating: Double?,
    val votes: Int,
    /** Sample shops are labelled and can never be dialled. */
    val sample: Boolean,
)

private val E164 = Regex("""\+[1-9]\d{7,14}""")

/** A dialer link only for a real shop with a well-formed number. */
fun telUri(shop: Shop): String? =
    shop.phone?.takeIf { !shop.sample && E164.matches(it) }?.let { "tel:$it" }

data class GeoPoint(val lat: Double, val lng: Double)

/** Great-circle distance in kilometres. */
fun distanceKm(a: GeoPoint, b: GeoPoint): Double {
    val dLat = Math.toRadians(b.lat - a.lat)
    val dLng = Math.toRadians(b.lng - a.lng)
    val h = sin(dLat / 2).pow(2) +
        cos(Math.toRadians(a.lat)) * cos(Math.toRadians(b.lat)) * sin(dLng / 2).pow(2)
    return 2 * 6371.0 * asin(sqrt(h))
}

/** Where shop data comes from. Replace the sample with a catalog-api client when it exists. */
interface ShopRepository {
    val isSample: Boolean

    fun byQrCode(code: String): Shop?

    /** Nearest first when [from] is known, otherwise by name. */
    fun list(from: GeoPoint?): List<Shop>
}

class SampleShopRepository : ShopRepository {
    override val isSample = true

    private val shops = listOf(
        Shop(
            "sample-appliance-care-kochi", "demo2kc", "Sample Appliance Care", "Appliance repair",
            "Kochi", 9.9312, 76.2673, phone = null, rating = 4.3, votes = 27, sample = true,
        ),
        Shop(
            "sample-mobile-point-chennai", "demo3mp", "Sample Mobile Point", "Mobile repair",
            "Chennai", 13.0827, 80.2707, phone = null, rating = null, votes = 3, sample = true,
        ),
    )

    override fun byQrCode(code: String) = shops.find { it.qrCode == code.lowercase() }

    override fun list(from: GeoPoint?): List<Shop> =
        if (from == null) shops.sortedBy { it.name }
        else shops.sortedBy { distanceKm(from, GeoPoint(it.lat, it.lng)) }
}
