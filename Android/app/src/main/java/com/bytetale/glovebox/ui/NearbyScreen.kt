package com.bytetale.glovebox.ui

import android.Manifest
import android.annotation.SuppressLint
import android.content.Context
import android.content.pm.PackageManager
import android.location.LocationManager
import android.os.CancellationSignal
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Card
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.core.content.ContextCompat
import androidx.core.location.LocationManagerCompat
import com.bytetale.glovebox.R
import com.bytetale.glovebox.data.GeoPoint
import com.bytetale.glovebox.data.Shop
import com.bytetale.glovebox.data.ShopRepository
import com.bytetale.glovebox.data.distanceKm

@Composable
fun NearbyScreen(shops: ShopRepository, onOpen: (Shop) -> Unit) {
    val context = LocalContext.current
    // Held in memory only: the location is never stored or sent anywhere.
    var here by remember { mutableStateOf<GeoPoint?>(null) }
    var message by remember { mutableStateOf<Int?>(null) }

    fun locate() {
        message = null
        currentLocation(context) { point ->
            here = point
            if (point == null) message = R.string.nearby_no_fix
        }
    }

    val permission = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
        if (granted) locate() else message = R.string.nearby_denied
    }

    LazyColumn(contentPadding = PaddingValues(20.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        item {
            OutlinedButton(
                onClick = {
                    if (hasLocationPermission(context)) locate()
                    else permission.launch(Manifest.permission.ACCESS_COARSE_LOCATION)
                },
                modifier = Modifier.fillMaxWidth(),
            ) { Text(stringResource(R.string.nearby_sort)) }
            message?.let { Text(stringResource(it)) }
        }
        items(shops.list(here), key = { it.slug }) { shop ->
            Card(onClick = { onOpen(shop) }, modifier = Modifier.fillMaxWidth()) {
                Column(Modifier.padding(16.dp)) {
                    Text(shop.name, style = MaterialTheme.typography.titleMedium)
                    Text("${shop.category} · ${shop.locality}")
                    Text(ratingText(shop))
                    here?.let {
                        Text(stringResource(R.string.distance_km, distanceKm(it, GeoPoint(shop.lat, shop.lng))))
                    }
                }
            }
        }
    }
}

@Composable
fun ratingText(shop: Shop): String {
    val rating = shop.rating ?: return stringResource(R.string.rating_new)
    return stringResource(R.string.rating_value, rating, shop.votes)
}

private fun hasLocationPermission(context: Context): Boolean =
    ContextCompat.checkSelfPermission(context, Manifest.permission.ACCESS_COARSE_LOCATION) ==
        PackageManager.PERMISSION_GRANTED

/** One approximate fix, or null when location is switched off. Call only with permission. */
@SuppressLint("MissingPermission")
private fun currentLocation(context: Context, onResult: (GeoPoint?) -> Unit) {
    val manager = context.getSystemService(LocationManager::class.java)
    val provider = listOf(LocationManager.NETWORK_PROVIDER, LocationManager.GPS_PROVIDER)
        .firstOrNull { it in manager.allProviders && manager.isProviderEnabled(it) }
    if (provider == null) {
        onResult(null)
        return
    }
    LocationManagerCompat.getCurrentLocation(
        manager,
        provider,
        null as CancellationSignal?,
        ContextCompat.getMainExecutor(context),
    ) { location -> onResult(location?.let { GeoPoint(it.latitude, it.longitude) }) }
}
