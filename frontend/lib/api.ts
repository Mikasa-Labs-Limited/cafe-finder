export type Cafe = {
  id: number; placeId: string; name: string; area: string; address: string;
  lat: number; lng: number; rating: number; reviews: number; phone: string; tags: string[];
  openNow: boolean; status: string; distanceKm?: number;
};
export type Meta = { areas: string[]; tags: string[] };
export type Filters = { q: string; area: string; tag: string; open: boolean; sort: string; pos: [number, number] | null };

const API = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

async function get<T>(path: string): Promise<T> {
  const res = await fetch(`${API}${path}`, { cache: "no-store" });
  if (!res.ok) throw new Error(`API ${res.status}`);
  return res.json();
}

export function fetchCafes(f: Filters): Promise<Cafe[]> {
  const p = new URLSearchParams();
  if (f.q) p.set("q", f.q);
  if (f.area) p.set("area", f.area);
  if (f.tag) p.set("tag", f.tag);
  if (f.open) p.set("open", "true");
  p.set("sort", f.sort);
  if (f.pos) { p.set("lat", String(f.pos[0])); p.set("lng", String(f.pos[1])); }
  return get<Cafe[]>(`/api/cafes?${p}`);
}

export const fetchMeta = () => get<Meta>("/api/meta");
