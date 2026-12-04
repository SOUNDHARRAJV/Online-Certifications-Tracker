export function safeExternalUrl(value) {
  if (!value || typeof value !== 'string') {
    return null;
  }
  try {
    const parsed = new URL(value.trim());
    if (parsed.protocol === 'http:' || parsed.protocol === 'https:') {
      return parsed.toString();
    }
    return null;
  } catch {
    return null;
  }
}

export function formatDate(value) {
  if (!value) {
    return '—';
  }
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return '—';
  }
  return new Intl.DateTimeFormat('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
  }).format(date);
}

export function formatDateTime(value) {
  if (!value) {
    return '—';
  }
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return '—';
  }
  return new Intl.DateTimeFormat('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
    hour: 'numeric',
    minute: '2-digit',
  }).format(date);
}

export function getRoleHomePath(role) {
  switch (role) {
    case 'admin':
      return '/admin';
    case 'mentor':
      return '/mentor';
    case 'student':
      return '/student';
    default:
      return '/login';
  }
}

export function getErrorMessage(error, fallback = 'Something went wrong.') {
  if (error && typeof error.message === 'string' && error.message.trim()) {
    return error.message;
  }
  return fallback;
}

export function getEnrollmentStatusBadge(status) {
  switch (status) {
    case 'verified':
    case 'approved':
    case 'completed':
      return { label: status === 'approved' ? 'Approved' : 'Verified', variant: 'success' };
    case 'submitted':
    case 'pending':
    case 'pending_verification':
      return { label: status === 'pending' ? 'Pending Review' : 'Pending Verification', variant: 'warning' };
    case 'pending_completion':
      return { label: 'Ready for Proof', variant: 'indigo' };
    case 'in_progress':
      return { label: 'In Progress', variant: 'info' };
    case 'enrolled':
      return { label: 'Enrolled', variant: 'neutral' };
    case 'rejected':
      return { label: 'Rejected', variant: 'danger' };
    case 'cancelled':
    case 'withdrawn':
      return { label: status === 'cancelled' ? 'Cancelled' : 'Withdrawn', variant: 'muted' };
    default:
      return { label: status || 'Unknown', variant: 'neutral' };
  }
}

export function getDifficultyBadge(difficulty) {
  switch ((difficulty || '').toLowerCase()) {
    case 'beginner':
      return { label: 'Beginner', variant: 'success' };
    case 'intermediate':
      return { label: 'Intermediate', variant: 'warning' };
    case 'advanced':
      return { label: 'Advanced', variant: 'danger' };
    default:
      return { label: difficulty || 'General', variant: 'neutral' };
  }
}
