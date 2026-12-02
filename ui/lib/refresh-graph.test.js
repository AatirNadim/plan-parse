import { it } from "node:test";
import assert from "node:assert/strict";
import { refreshGraph } from "./refresh-graph.js";
import { computeBlastRadius, prepareBlastGraphIndex } from "./blast-radius.js";

it("refreshes an edited graph and rebuilds its dependency index", () => {
  const graph = {
    nodes: [{ data: { id: "a" } }, { data: { id: "b" } }],
    edges: [{ data: { id: "edge", source: "a", target: "b" } }],
  };
  prepareBlastGraphIndex(graph);
  graph.edges[0].data.source = "b";
  graph.edges[0].data.target = "a";
  const refreshed = refreshGraph(graph);
  prepareBlastGraphIndex(refreshed);
  assert.notEqual(refreshed, graph);
  assert.deepEqual(computeBlastRadius("a", refreshed).all.map((node) => node.id), ["b"]);
});

it("rejects invalid graph structures without changing them", () => {
  const graph = { nodes: [{ data: { id: "a" } }], edges: [{ data: { id: "e", source: "a", target: "missing" } }] };
  assert.throws(() => refreshGraph(graph), /missing node/);
  assert.throws(() => refreshGraph({ nodes: [graph.nodes[0], graph.nodes[0]], edges: [] }), /duplicate node/);
  assert.equal(graph.edges[0].data.target, "missing");
});
