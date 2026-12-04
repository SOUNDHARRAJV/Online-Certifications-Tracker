const inputBase =
  'block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 placeholder-slate-400 shadow-sm transition focus:border-indigo-500 focus:outline-none focus:ring-2 focus:ring-indigo-500/20 disabled:bg-slate-100 disabled:text-slate-500';

export function InputField({ label, id, error, helper, className = '', ...props }) {
  return (
    <div className={className}>
      {label && (
        <label htmlFor={id} className="mb-1.5 block text-xs font-semibold text-slate-700">
          {label}
        </label>
      )}
      <input
        id={id}
        className={`${inputBase} ${error ? 'border-rose-400 focus:border-rose-500 focus:ring-rose-500/20' : ''}`}
        {...props}
      />
      {error && <p className="mt-1 text-xs text-rose-600">{error}</p>}
      {!error && helper && <p className="mt-1 text-xs text-slate-500">{helper}</p>}
    </div>
  );
}

export function SelectField({ label, id, error, children, className = '', ...props }) {
  return (
    <div className={className}>
      {label && (
        <label htmlFor={id} className="mb-1.5 block text-xs font-semibold text-slate-700">
          {label}
        </label>
      )}
      <select
        id={id}
        className={`${inputBase} ${error ? 'border-rose-400 focus:border-rose-500 focus:ring-rose-500/20' : ''}`}
        {...props}
      >
        {children}
      </select>
      {error && <p className="mt-1 text-xs text-rose-600">{error}</p>}
    </div>
  );
}

export function TextareaField({ label, id, error, helper, className = '', rows = 3, ...props }) {
  return (
    <div className={className}>
      {label && (
        <label htmlFor={id} className="mb-1.5 block text-xs font-semibold text-slate-700">
          {label}
        </label>
      )}
      <textarea
        id={id}
        rows={rows}
        className={`${inputBase} ${error ? 'border-rose-400 focus:border-rose-500 focus:ring-rose-500/20' : ''}`}
        {...props}
      />
      {error && <p className="mt-1 text-xs text-rose-600">{error}</p>}
      {!error && helper && <p className="mt-1 text-xs text-slate-500">{helper}</p>}
    </div>
  );
}
