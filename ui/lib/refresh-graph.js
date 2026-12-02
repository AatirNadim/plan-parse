/** Validate the graph used by the canvas and return a fresh graph identity. */
export function refreshGraph(graph) {
  if (!graph || !Array.isArray(graph.nodes) || !Array.isArray(graph.edges)) {
    throw new Error("Graph must contain node and edge arrays.");
  }
  const ids = new Set();
  for (const node of graph.nodes) {
    const id = node?.data?.id;
    if (typeof id !== "string" || !id || ids.has(id)) {
      throw new Error("Graph contains a missing or duplicate node ID.");
    }
    ids.add(id);
  }
  const edgeIds = new Set();
  for (const edge of graph.edges) {
    const { id, source, target } = edge?.data || {};
    if (typeof id !== "string" || !id || edgeIds.has(id) || ids.has(id)) {
      throw new Error("Graph contains a missing or duplicate edge ID.");
    }
    if (!ids.has(source) || !ids.has(target)) {
      throw new Error(`Edge ${id} references a missing node.`);
    }
    edgeIds.add(id);
  }
  return { ...graph, nodes: [...graph.nodes], edges: [...graph.edges] };
}
