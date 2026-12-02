// Thin fetch wrapper. Errors carry the server's {error, message, details}.
export class ApiError extends Error {
  constructor(status, body) {
    super(body?.message || body?.error || `Request failed (${status})`)
    this.status = status
    this.code = body?.error
    this.details = body?.details
  }
}

async function call(method, path, body) {
  const res = await fetch('/api' + path, {
    method,
    headers: body ? { 'Content-Type': 'application/json' } : undefined,
    body: body ? JSON.stringify(body) : undefined,
  })
  const data = res.status === 204 ? null : await res.json().catch(() => null)
  if (!res.ok) throw new ApiError(res.status, data)
  return data
}

export const api = {
  meta: () => call('GET', '/meta'),
  list: () => call('GET', '/campaigns'),
  get: (id) => call('GET', `/campaigns/${id}`),
  create: (brief) => call('POST', '/campaigns', { brief }),
  putRule: (id, rule, version) => call('PUT', `/campaigns/${id}/rule`, { rule, version }),
  putBrief: (id, brief, version) => call('PUT', `/campaigns/${id}/brief`, { brief, version }),
  putName: (id, name, version) => call('PUT', `/campaigns/${id}/name`, { name, version }),
  putContent: (id, content, contentB, version) => call('PUT', `/campaigns/${id}/content`, { content, content_b: contentB, version }),
  approve: (id, version, sendAt) => call('POST', `/campaigns/${id}/approve`, sendAt ? { version, send_at: sendAt } : { version }),
  cancel: (id, version) => call('POST', `/campaigns/${id}/cancel`, { version }),
  deleteCampaigns: (ids) => call('POST', '/campaigns/delete', { ids }),
  duplicate: (id) => call('POST', `/campaigns/${id}/duplicate`),
  countRule: (rule) => call('POST', '/audience/count', { rule }),
  segments: {
    list: () => call('GET', '/segments'),
    create: (name, rule) => call('POST', '/segments', { name, rule }),
    update: (id, name, rule) => call('PUT', `/segments/${id}`, { name, rule }),
    remove: (id) => call('DELETE', `/segments/${id}`),
  },
  templates: {
    list: () => call('GET', '/templates'),
    create: (name, brief) => call('POST', '/templates', { name, brief }),
    update: (id, name, brief) => call('PUT', `/templates/${id}`, { name, brief }),
    remove: (id) => call('DELETE', `/templates/${id}`),
  },
  settings: {
    get: () => call('GET', '/settings'),
    put: (s) => call('PUT', '/settings', s),
  },
}

// stream opens an SSE endpoint and dispatches named events to handlers. Returns a close function.
export function stream(path, handlers) {
  const es = new EventSource('/api' + path)
  for (const [name, fn] of Object.entries(handlers)) {
    es.addEventListener(name, (e) => fn(e.data ? JSON.parse(e.data) : null))
  }
  return () => es.close()
}
