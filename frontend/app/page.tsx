"use client";
import dynamic from "next/dynamic";
import { useCallback, useEffect, useState } from "react";
import CafeCard from "@/components/CafeCard";
import { Cafe, Filters, Meta, fetchCafes, fetchMeta } from "@/lib/api";

const CafeMap = dynamic(() => import("@/components/CafeMap"), {
  ssr: false,
  loading: () => <div className="h-full animate-pulse bg-slate-200 dark:bg-ink-800" />,
});

const field = "rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm dark:border-ink-700 dark:bg-ink-900 focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-500/30";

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
      <header className="relative overflow-hidden bg-ink-950 bg-[radial-gradient(ellipse_at_top_right,rgba(3,100,251,0.45),transparent_60%)] px-5 py-6 text-white">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center gap-5">
          <img src="/logo-dark.png" alt="Mikasa Labs — Technology Without Limits" className="h-24 w-auto rounded-xl ring-1 ring-white/15 sm:h-28" />
          <div>
            <h1 className="bg-gradient-to-r from-white to-silver bg-clip-text text-3xl font-extrabold tracking-tight text-transparent sm:text-4xl">Nairobi Cafe Finder</h1>
            <p className="mt-1 text-sm tracking-wide text-slate-300">Find your next favourite cafe in Westlands, Kilimani, Karen and beyond.</p>
          </div>
        </div>
        <div className="absolute inset-x-0 bottom-0 h-px bg-gradient-to-r from-transparent via-brand-500 to-transparent" />
      </header>

      <div className="sticky top-0 z-10 border-b border-slate-200 bg-white/95 px-5 py-3 backdrop-blur dark:border-ink-800 dark:bg-ink-950/95">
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
          <button onClick={() => set({ open: !f.open })} className={`rounded-full border px-4 py-2 text-sm ${f.open ? "border-brand-600 bg-brand-600 text-white dark:border-brand-500 dark:bg-brand-500" : "border-slate-300 dark:border-ink-700"}`}>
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
        <aside className="h-80 overflow-hidden rounded-2xl border border-slate-200 dark:border-ink-800 lg:sticky lg:top-20 lg:h-[calc(100vh-7rem)]">
          <CafeMap cafes={cafes} selected={selected} onSelect={select} />
        </aside>
      </main>

      <footer className="border-t border-slate-200 px-5 py-8 dark:border-ink-800">
        <div className="mx-auto flex max-w-6xl flex-col items-center gap-3 text-center text-xs text-slate-500">
          <img src="/logo-light.png" alt="Mikasa Labs" className="h-16 w-auto mix-blend-multiply dark:hidden" />
          <img src="/logo-dark.png" alt="Mikasa Labs" className="hidden h-16 w-auto rounded-lg dark:block" />
          <p>© 2026 Mikasa Labs Limited · Technology Without Limits</p>
        </div>
      </footer>
    </>
  );
}
