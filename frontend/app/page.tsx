"use client";
import dynamic from "next/dynamic";
import { useCallback, useEffect, useState } from "react";
import CafeCard from "@/components/CafeCard";
import { Cafe, Filters, Meta, fetchCafes, fetchMeta } from "@/lib/api";

const CafeMap = dynamic(() => import("@/components/CafeMap"), {
  ssr: false,
  loading: () => <div className="h-full animate-pulse bg-slate-200 dark:bg-slate-800" />,
});

const field = "rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm dark:border-slate-700 dark:bg-slate-900";

export default function Home() {
  const [f, setF] = useState<Filters>({ q: "", area: "", tag: "", open: false, sort: "rating", pos: null });
  const [meta, setMeta] = useState<Meta>({ areas: [], tags: [] });
  const [cafes, setCafes] = useState<Cafe[]>([]);
  const [selected, setSelected] = useState<string | null>(null);
  const [error, setError] = useState("");
  const select = useCallback((id: string) => setSelected(id), []);
  const set = (p: Partial<Filters>) => setF((prev) => ({ ...prev, ...p }));

  useEffect(() => { fetchMeta().then(setMeta).catch(() => setError("Can't reach the API. Is the backend running on :8080?")); }, []);

  useEffect(() => {
    const t = setTimeout(() => {
      fetchCafes(f).then((r) => { setCafes(r); setError(""); }).catch(() => setError("Can't reach the API. Is the backend running on :8080?"));
    }, 250);
    return () => clearTimeout(t);
  }, [f]);

  useEffect(() => {
    if (f.sort === "near" && !f.pos) {
      navigator.geolocation?.getCurrentPosition(
        (p) => set({ pos: [p.coords.latitude, p.coords.longitude] }),
        () => set({ sort: "rating" })
      );
    }
  }, [f.sort, f.pos]);

  return (
    <>
      <header className="bg-gradient-to-br from-brand-900 via-brand-600 to-silver px-5 py-7 text-white">
        <div className="mx-auto max-w-6xl">
          <div className="flex items-center gap-2 text-xs tracking-wider opacity-90">
            <span className="grid h-7 w-7 place-items-center rounded-lg bg-gradient-to-br from-slate-100 to-silver font-extrabold text-brand-900">M</span>
            MIKASA LABS · Technology Without Limits
          </div>
          <h1 className="mt-3 text-3xl font-bold sm:text-4xl">Nairobi Cafe Finder</h1>
          <p className="opacity-90">Find your next favourite cafe in Westlands, Kilimani, Karen and beyond.</p>
        </div>
      </header>

      <div className="sticky top-0 z-10 border-b border-slate-200 bg-slate-50/95 px-5 py-3 backdrop-blur dark:border-slate-800 dark:bg-slate-950/95">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center gap-2">
          <input className={`${field} w-full sm:w-72`} type="search" placeholder="Search name, area or vibe…" value={f.q} onChange={(e) => set({ q: e.target.value })} />
          <select className={field} value={f.area} onChange={(e) => set({ area: e.target.value })}>
            <option value="">All areas</option>
            {meta.areas.map((a) => <option key={a}>{a}</option>)}
          </select>
          <select className={field} value={f.tag} onChange={(e) => set({ tag: e.target.value })}>
            <option value="">Any vibe</option>
            {meta.tags.map((t) => <option key={t}>{t}</option>)}
          </select>
          <select className={field} value={f.sort} onChange={(e) => set({ sort: e.target.value })}>
            <option value="rating">Top rated</option>
            <option value="reviews">Most reviewed</option>
            <option value="near">Nearest to me</option>
          </select>
          <button onClick={() => set({ open: !f.open })} className={`rounded-full border px-4 py-2 text-sm ${f.open ? "border-brand-600 bg-brand-600 text-white" : "border-slate-300 dark:border-slate-700"}`}>
            Open now
          </button>
        </div>
      </div>

      <main className="mx-auto grid max-w-6xl gap-5 px-5 py-5 lg:grid-cols-[1fr_420px]">
        <section>
          <p className="mb-3 text-sm text-slate-500">{error || `${cafes.length} cafe${cafes.length === 1 ? "" : "s"} found`}</p>
          <div className="grid gap-3 sm:grid-cols-2">
            {cafes.map((c) => <CafeCard key={c.placeId} c={c} active={c.placeId === selected} onClick={() => setSelected(c.placeId)} />)}
          </div>
        </section>
        <aside className="h-80 overflow-hidden rounded-2xl border border-slate-200 dark:border-slate-800 lg:sticky lg:top-20 lg:h-[calc(100vh-7rem)]">
          <CafeMap cafes={cafes} selected={selected} onSelect={select} />
        </aside>
      </main>
    </>
  );
}
