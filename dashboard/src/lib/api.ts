// Thin client for the NebulaFiles REST API.
const BASE = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080/api/v1';

export async function listShares() {
  const res = await fetch(`${BASE}/shares`);
  if (!res.ok) throw new Error(`shares: ${res.status}`);
  return res.json();
}
