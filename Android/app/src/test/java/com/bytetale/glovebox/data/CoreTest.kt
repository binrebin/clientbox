package com.bytetale.glovebox.data

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class CoreTest {
    private val shops = SampleShopRepository()

    @Test
    fun readsTheCodeFromStickerAndAppLinks() {
        assertEquals("demo2kc", qrCodeFrom("https://shops.test/q/DEMO2KC"))
        assertEquals("demo2kc", qrCodeFrom("http://192.168.1.5:3000/q/demo2kc?utm=x"))
        assertEquals("demo3mp", qrCodeFrom("glovebox://q/demo3mp"))
    }

    @Test
    fun rejectsOtherLinks() {
        listOf(
            "", "demo2kc", "tel:+910000000000", "https://shops.test/q/ab",
            "https://shops.test/x/demo2kc", "https://shops.test/q/demo2kc/more",
            "glovebox://other/demo2kc", "glovebox://q/../etc", "not a url",
        ).forEach { assertNull(it, qrCodeFrom(it)) }
    }

    @Test
    fun readsTheCatalogReply() {
        val body = """{"shops":[{"slug":"a","qrCode":"abcd2345","name":"A","category":"","locality":"Kochi",
            "lat":9.9,"lng":76.2,"phone":null,"rating":null,"votes":2,"sample":false,"region":"Kerala"},
            {"slug":"b","qrCode":"efgh6789","name":"B","category":"Repair","locality":"Kochi",
            "lat":9.8,"lng":76.1,"phone":"+910000000000","rating":3.72,"votes":5,"sample":false}]}"""
        val live = LoadedShopRepository(parseShops(body))
        assertNull(live.byQrCode("abcd2345")!!.phone)
        assertNull(live.byQrCode("abcd2345")!!.rating)
        assertEquals("tel:+910000000000", telUri(live.byQrCode("EFGH6789")!!))
        assertEquals(3.72, live.byQrCode("efgh6789")!!.rating!!, 1e-9)
    }

    @Test(expected = org.json.JSONException::class)
    fun refusesAnUnexpectedReply() {
        parseShops("""{"error":"the catalog is unavailable"}""")
    }

    @Test
    fun listsNearestFirst() {
        val nearChennai = GeoPoint(13.0, 80.2)
        assertEquals("demo3mp", shops.list(nearChennai).first().qrCode)
        assertEquals("demo2kc", shops.list(null).first().qrCode)
    }

    @Test
    fun measuresKochiToChennai() {
        val km = distanceKm(GeoPoint(9.9312, 76.2673), GeoPoint(13.0827, 80.2707))
        assertTrue("$km", km in 540.0..580.0)
    }

    @Test
    fun dialsOnlyRealShopsWithWellFormedNumbers() {
        val real = shops.byQrCode("demo2kc")!!.copy(sample = false, phone = "+910000000000")
        assertEquals("tel:+910000000000", telUri(real))
        assertNull(telUri(real.copy(sample = true)))
        assertNull(telUri(real.copy(phone = null)))
        assertNull(telUri(real.copy(phone = "12;ext=9")))
    }
}
