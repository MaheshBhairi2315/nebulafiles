// NebulaFiles dashboard — overview page (skeleton).
// Real widgets (capacity, shares, health, alerts) are tracked in GitHub issues.
export default function Home() {
  return (
    <main style={{ fontFamily: 'system-ui', padding: 32 }}>
      <h1>🗄️ NebulaFiles</h1>
      <p>Distributed file-services administration dashboard.</p>
      <ul>
        <li>Shares &amp; exports</li>
        <li>Users, groups &amp; permissions</li>
        <li>Snapshots &amp; replication</li>
        <li>Cluster health &amp; alerts</li>
      </ul>
      <p>See <a href="https://github.com/MaheshBhairi2315/nebula-files/issues">open issues</a> for the build plan.</p>
    </main>
  );
}
