export async function checkHealth(request = fetch) {
  try {
    const response = await request('/api/health', { signal: AbortSignal.timeout(5000) })
    return response.ok && (await response.json())?.status === 'ok'
  } catch {
    return false
  }
}
