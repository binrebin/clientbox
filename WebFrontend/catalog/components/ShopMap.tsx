"use client";

import "maplibre-gl/dist/maplibre-gl.css";
import { useEffect, useRef, useState } from "react";

type Pin = { name: string; href: string; lat: number; lng: number };

/** Enhancement only: the server-rendered shop list carries the same links. */
export function ShopMap({ pins, tileUrl, label }: { pins: Pin[]; tileUrl: string; label: string }) {
  const el = useRef<HTMLDivElement>(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    let disposed = false;
    let remove = () => {};
    void import("maplibre-gl").then(({ Map, Marker, Popup, NavigationControl, getVersion, setWorkerUrl }) => {
      if (disposed || !el.current) return;
      // Phones without WebGL2 cannot draw the map; hide it and leave the list.
      if (!document.createElement("canvas").getContext("webgl2")) return setFailed(true);
      // Served from public/ (see scripts/copy-maplibre-worker.mjs).
      setWorkerUrl(`/maplibre/${getVersion()}/maplibre-gl-worker.mjs`);
      const map = new Map({
        container: el.current,
        center: [78.5, 11.5],
        zoom: 5,
        style: {
          version: 8,
          sources: {
            base: { type: "raster", tiles: [tileUrl], tileSize: 256, attribution: "© OpenStreetMap contributors" },
          },
          layers: [{ id: "base", type: "raster", source: "base" }],
        },
      });
      map.addControl(new NavigationControl());
      for (const p of pins) {
        const link = document.createElement("a");
        link.href = p.href;
        link.textContent = p.name;
        new Marker().setLngLat([p.lng, p.lat]).setPopup(new Popup().setDOMContent(link)).addTo(map);
      }
      remove = () => map.remove();
    }).catch(() => {
      if (!disposed) setFailed(true);
    });
    return () => {
      disposed = true;
      remove();
    };
  }, [pins, tileUrl]);

  if (failed) return null;
  return <div ref={el} className="map" role="region" aria-label={label} />;
}
