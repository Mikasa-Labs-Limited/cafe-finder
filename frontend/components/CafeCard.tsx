import type { Cafe } from "@/lib/api";

export default function CafeCard({ c, active, onClick }: { c: Cafe; active: boolean; onClick: () => void }) {
  const dir = `https://www.google.com/maps/dir/?api=1&destination=${c.lat},${c.lng}&destination_place_id=${c.placeId}`;
  const maps = `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(c.name + " Nairobi")}&query_place_id=${c.placeId}`;
  return (
    <article
      onClick={onClick}
      className={`flex cursor-pointer flex-col gap-2 rounded-2xl border bg-white p-4 dark:bg-slate-900 ${
        active ? "border-brand-600 ring-2 ring-brand-600/30" : "border-slate-200 dark:border-slate-800"
      }`}
    >
      <div className="flex justify-between gap-3">
        <h2 className="font-semibold">{c.name}</h2>
        <span className="whitespace-nowrap font-bold">
          ★ {c.rating.toFixed(1)} <small className="font-normal text-slate-500">({c.reviews.toLocaleString()})</small>
        </span>
      </div>
      <p className="text-sm text-slate-500">
        {c.area}
        {c.distanceKm !== undefined && ` · ${c.distanceKm.toFixed(1)} km away`}
      </p>
      <p className={`text-sm font-semibold ${c.openNow ? "text-green-700 dark:text-green-400" : "text-red-700 dark:text-red-400"}`}>{c.status}</p>
      <div className="flex flex-wrap gap-1.5">
        {c.tags.map((t) => (
          <span key={t} className="rounded-md border border-slate-200 px-2 py-0.5 text-xs text-slate-500 dark:border-slate-700">{t}</span>
        ))}
      </div>
      <div className="mt-1 flex gap-2 text-center text-sm font-semibold" onClick={(e) => e.stopPropagation()}>
        <a href={dir} target="_blank" rel="noopener noreferrer" className="flex-1 rounded-lg bg-brand-600 py-2 text-white dark:text-slate-950 dark:bg-brand-400">Directions</a>
        <a href={maps} target="_blank" rel="noopener noreferrer" className="flex-1 rounded-lg border border-slate-200 py-2 dark:border-slate-700">Maps</a>
        {c.phone && <a href={`tel:${c.phone.replace(/\s/g, "")}`} className="flex-1 rounded-lg border border-slate-200 py-2 dark:border-slate-700">Call</a>}
      </div>
    </article>
  );
}
