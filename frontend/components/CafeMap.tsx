"use client";
import { useEffect, useRef } from "react";
import L from "leaflet";
import "leaflet/dist/leaflet.css";
import type { Cafe } from "@/lib/api";

type Props = { cafes: Cafe[]; selected: string | null; onSelect: (placeId: string) => void };

export default function CafeMap({ cafes, selected, onSelect }: Props) {
  const el = useRef<HTMLDivElement>(null);
  const map = useRef<L.Map | null>(null);
  const layer = useRef<L.LayerGroup | null>(null);

  useEffect(() => {
    if (!el.current) return;
    const m = L.map(el.current).setView([-1.2921, 36.8219], 12);
    L.tileLayer("https://tile.openstreetmap.org/{z}/{x}/{y}.png", {
      attribution: "© OpenStreetMap contributors", maxZoom: 19,
    }).addTo(m);
    map.current = m;
    layer.current = L.layerGroup().addTo(m);
    return () => { m.remove(); map.current = null; layer.current = null; };
  }, []);

  useEffect(() => {
    const g = layer.current;
    if (!g) return;
    g.clearLayers();
    cafes.forEach((c) =>
      L.circleMarker([c.lat, c.lng], {
        radius: c.placeId === selected ? 11 : 7, color: "#0050e8", weight: 2,
        fillColor: c.openNow ? "#22c55e" : "#c0c8d7", fillOpacity: 0.9,
      }).bindTooltip(c.name).on("click", () => onSelect(c.placeId)).addTo(g)
    );
  }, [cafes, selected, onSelect]);

  useEffect(() => {
    const c = cafes.find((x) => x.placeId === selected);
    if (c) map.current?.flyTo([c.lat, c.lng], 15);
  }, [selected]); // eslint-disable-line react-hooks/exhaustive-deps

  return <div ref={el} className="h-full w-full" />;
}
