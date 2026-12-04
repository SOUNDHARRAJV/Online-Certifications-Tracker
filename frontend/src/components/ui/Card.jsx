export function Card({ children, className = '', padding = 'p-5' }) {
  return (
    <section
      className={`rounded-2xl border border-slate-200/90 bg-white shadow-sm ${padding} ${className}`}
    >
      {children}
    </section>
  );
}

export function StatCard({ label, value, helper, icon: Icon, accent = 'indigo' }) {
  const accentMap = {
    indigo: 'bg-indigo-50 text-indigo-600',
    emerald: 'bg-emerald-50 text-emerald-600',
    amber: 'bg-amber-50 text-amber-600',
    sky: 'bg-sky-50 text-sky-600',
    slate: 'bg-slate-100 text-slate-700',
  };
  return (
    <Card className="flex items-start justify-between gap-4">
      <div className="min-w-0">
        <p className="text-xs font-medium uppercase tracking-wide text-slate-500">{label}</p>
        <p className="mt-2 text-2xl font-semibold tracking-tight text-slate-900">{value}</p>
        {helper && <p className="mt-1 text-xs text-slate-500">{helper}</p>}
      </div>
      {Icon && (
        <div
          className={`flex h-10 w-10 shrink-0 items-center justify-center rounded-xl ${
            accentMap[accent] || accentMap.indigo
          }`}
        >
          <Icon className="h-5 w-5" />
        </div>
      )}
    </Card>
  );
}
