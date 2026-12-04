export function Spinner({ size = 'md', className = '' }) {
  const sizes = {
    sm: 'h-4 w-4 border-2',
    md: 'h-6 w-6 border-2',
    lg: 'h-10 w-10 border-[3px]',
  };
  return (
    <span
      role="status"
      aria-label="Loading"
      className={`inline-block animate-spin rounded-full border-slate-300 border-t-indigo-600 ${sizes[size] || sizes.md} ${className}`}
    />
  );
}

export function FullPageSpinner({ label = 'Loading...' }) {
  return (
    <div className="flex min-h-screen flex-col items-center justify-center gap-3 bg-slate-50 px-4">
      <Spinner size="lg" />
      <p className="text-sm font-medium text-slate-600">{label}</p>
    </div>
  );
}
