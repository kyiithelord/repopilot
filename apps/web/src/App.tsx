import { useCallback, useEffect, useMemo, useState } from 'react';
import { ReactFlow, Background, Controls, MiniMap, Position, type Edge, type Node } from '@xyflow/react';

type Evidence = { path: string; start_line: number; end_line: number; language: string; resolution: string; confidence: string };
type GraphNode = { id: string; type: string; name: string; evidence: Evidence };
type GraphEdge = { id: string; type: string; source: string; target: string };
type Graph = { schema_version: string; analysis_id: string; snapshot_id: string; nodes: GraphNode[]; edges: GraphEdge[] };
type FileInfo = { path: string; language: string; bytes: number };
type CreateResponse = { id: string; files: number; nodes: number; coverage?: { complete: boolean; limit_reason: string | null; analyzed_files: number; analyzed_bytes: number } };

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const response = await fetch(url, init);
  if (!response.ok) {
    const body = await response.json().catch(() => null);
    throw new Error(body?.error?.message ?? `Request failed (${response.status})`);
  }
  return response.json() as Promise<T>;
}

const maxVisible = 24;

function layout(graph: Graph, search: string): { nodes: Node[]; edges: Edge[] } {
  const matched = graph.nodes.filter((item) => !search || `${item.name} ${item.type} ${item.evidence.path}`.toLowerCase().includes(search.toLowerCase()));
  const visible = matched.slice(0, maxVisible);
  const positions = new Map<number, number>();
  const nodes: Node[] = visible.map((item) => {
    const col = item.type === 'repository' ? 0 : item.type === 'file' ? 1 : item.type === 'module' ? 2 : 3;
    const row = positions.get(col) ?? 0;
    positions.set(col, row + 1);
    return {
      id: item.id,
      data: { label: <span className="graph-node-label" title={item.name}>{item.name}</span> },
      position: { x: col * 280, y: row * 76 },
      sourcePosition: Position.Right,
      targetPosition: Position.Left,
      style: { width: 220 },
    };
  });
  const ids = new Set(nodes.map((node) => node.id));
  const edges: Edge[] = graph.edges.filter((edge) => ids.has(edge.source) && ids.has(edge.target)).map((edge) => ({ id: edge.id, source: edge.source, target: edge.target, animated: false }));
  return { nodes, edges };
}

export default function App() {
  const [path, setPath] = useState('.');
  const [scope, setScope] = useState('');
  const [analysis, setAnalysis] = useState<CreateResponse | null>(null);
  const [graph, setGraph] = useState<Graph | null>(null);
  const [files, setFiles] = useState<FileInfo[]>([]);
  const [selected, setSelected] = useState<GraphNode | null>(null);
  const [selectedEdge, setSelectedEdge] = useState<GraphEdge | null>(null);
  const [source, setSource] = useState<string>('');
  const [view, setView] = useState<'graph' | 'source' | 'docs'>('graph');
  const [docs, setDocs] = useState('');
  const [search, setSearch] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const diagram = useMemo(() => graph ? layout(graph, search) : { nodes: [], edges: [] }, [graph, search]);

  const openFile = useCallback(async (filePath: string) => {
    if (!analysis) return;
    setError('');
    try {
      const encoded = filePath.split('/').map(encodeURIComponent).join('/');
      const response = await fetch(`/api/v1/analyses/${analysis.id}/files/${encoded}`);
      if (!response.ok) throw new Error('Source file changed since analysis or is unavailable. Reanalyze the repository.');
      setSource(await response.text());
      setView('source');
    } catch (cause) { setError(String(cause)); }
  }, [analysis]);

  async function start(event: React.FormEvent) {
    event.preventDefault(); setBusy(true); setError(''); setGraph(null); setAnalysis(null); setSelected(null); setSelectedEdge(null);
    try {
      const created = await request<CreateResponse>('/api/v1/analyses', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ path, scope: path.startsWith('https://') ? scope : '' }) });
      setAnalysis(created);
      const base = `/api/v1/analyses/${created.id}`;
      const [newGraph, newFiles] = await Promise.all([request<Graph>(`${base}/graph`), request<FileInfo[]>(`${base}/files`)]);
      setGraph(newGraph); setFiles(newFiles); setView('graph');
      const response = await fetch(`${base}/onboarding`);
      if (response.ok) setDocs(await response.text());
    } catch (cause) { setError(cause instanceof Error ? cause.message : String(cause)); }
    finally { setBusy(false); }
  }

  async function removeAnalysis() {
    if (!analysis) return;
    setError('');
    try {
      const response = await fetch(`/api/v1/analyses/${analysis.id}`, { method: 'DELETE' });
      if (!response.ok) throw new Error(`Delete failed (${response.status})`);
      setAnalysis(null); setGraph(null); setFiles([]); setSelected(null); setSelectedEdge(null); setSource('');
    } catch (cause) { setError(cause instanceof Error ? cause.message : String(cause)); }
  }

  useEffect(() => { if (!analysis) setDocs(''); }, [analysis]);

  return <div className="app">
    <header className="topbar"><div className="brand"><span className="brand-mark">R</span><span>RepoPilot</span><small>Code intelligence</small></div><span className="pill">Local analysis · No AI key</span></header>
    <section className="importbar">
      <form onSubmit={start}><label htmlFor="source-path">Local path or public GitHub URL</label><div className="import-controls"><input id="source-path" value={path} onChange={(event) => setPath(event.target.value)} placeholder="examples/four-languages or https://github.com/owner/repo" /><button disabled={busy}>{busy ? 'Analyzing…' : 'Analyze repository'}</button>{analysis && <button type="button" className="secondary" onClick={removeAnalysis}>Delete result</button>}</div></form>
      {path.startsWith('https://') && <div className="scope-control"><label htmlFor="scope-path">GitHub subfolder (optional)</label><input id="scope-path" value={scope} onChange={(event) => setScope(event.target.value)} placeholder="e.g. addons/sale" /></div>}
      {error && <p role="alert" className="error">{error}</p>}
      {analysis?.coverage && !analysis.coverage.complete && <p role="status" className="coverage-warning">Partial analysis: the {analysis.coverage.limit_reason?.replace('_', ' ')} was reached after {analysis.coverage.analyzed_files} files. The graph and onboarding guide cover only those files. For a GitHub repository, enter a subfolder to analyze one area in more detail.</p>}
    </section>
    {graph && analysis ? <div className="workspace">
      <aside className="panel sidebar"><div className="panel-heading"><strong>Repository</strong><small>{files.length} analyzed files</small></div><input aria-label="Filter graph" value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Search graph" className="search" /><div className="file-list">{files.filter((file) => file.path.toLowerCase().includes(search.toLowerCase())).map((file) => <button key={file.path} onClick={() => openFile(file.path)}><span>{file.path}</span><small>{file.language}</small></button>)}</div></aside>
      <main className="panel center"><div className="tabs"><button className={view === 'graph' ? 'active' : ''} onClick={() => setView('graph')}>Architecture graph</button><button className={view === 'source' ? 'active' : ''} onClick={() => setView('source')}>Source</button><button className={view === 'docs' ? 'active' : ''} onClick={() => setView('docs')}>Onboarding</button></div>
        {view === 'graph' && <div className="graph-wrap"><div className="graph-note">{graph.nodes.length} nodes · {graph.edges.length} edges · showing {diagram.nodes.length}{graph.nodes.length > maxVisible ? ' · search to find more' : ''}</div><div className="graph-canvas"><ReactFlow key={`${graph.analysis_id}:${search}`} nodes={diagram.nodes} edges={diagram.edges} defaultViewport={{ x: 36, y: 28, zoom: 1 }} nodesConnectable={false} onNodeClick={(_, node) => { const item = graph.nodes.find((candidate) => candidate.id === node.id) ?? null; setSelected(item); setSelectedEdge(null); }} onEdgeClick={(_, edge) => { setSelectedEdge(graph.edges.find((candidate) => candidate.id === edge.id) ?? null); setSelected(null); }}><Background /><Controls /><MiniMap /></ReactFlow></div></div>}
        {view === 'source' && <pre className="source-preview"><code>{source || 'Choose a file from the left panel.'}</code></pre>}
        {view === 'docs' && <pre className="document">{docs}</pre>}
      </main>
      <aside className="panel details"><div className="panel-heading"><strong>Details</strong><small>Source evidence</small></div>{selected ? <div className="detail-body"><span className="kind">{selected.type}</span><h2>{selected.name}</h2><p><strong>Path</strong><br />{selected.evidence.path || 'Repository root'}</p><p><strong>Lines</strong><br />{selected.evidence.start_line}–{selected.evidence.end_line}</p><p><strong>Resolution</strong><br />{selected.evidence.resolution} · {selected.evidence.confidence} confidence</p>{selected.evidence.path && <button onClick={() => openFile(selected.evidence.path)}>Open source</button>}</div> : selectedEdge ? <div className="detail-body"><span className="kind">{selectedEdge.type}</span><h2>Relationship</h2><p><strong>From</strong><br />{graph.nodes.find((node) => node.id === selectedEdge.source)?.name ?? selectedEdge.source}</p><p><strong>To</strong><br />{graph.nodes.find((node) => node.id === selectedEdge.target)?.name ?? selectedEdge.target}</p></div> : <p className="muted">Select a graph node or connection to inspect it.</p>}</aside>
    </div> : <div className="welcome"><div className="welcome-icon">R</div><h1>Understand a repository from its source</h1><p>Analyze a public GitHub URL or a directory mounted inside the configured source root. RepoPilot extracts real files, declarations, and imports, then links each finding to source lines.</p><div className="steps"><span>1. Enter a path or URL</span><span>2. Analyze</span><span>3. Explore the graph</span></div></div>}
  </div>;
}
