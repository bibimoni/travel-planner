// Behaviour of the stub Harness's /probe: every configured destination must return 2xx.
// The stub stands in for the real Harness until ticket 03, so this guards the one thing it
// claims: that the sandbox can actually reach the LLM host and Gin, not merely connect.
import assert from "node:assert/strict";
import test from "node:test";
import { probe } from "./stub.mjs";

// A throwaway server answering with `status`, to stand in for the LLM and Gin.
async function serve(status) {
  const server = (await import("node:http")).createServer((req, res) => {
    res.writeHead(status, { "content-type": "application/json" });
    res.end(JSON.stringify({ ok: status < 300 }));
  });
  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
  return { url: `http://127.0.0.1:${server.address().port}/`, close: () => server.close() };
}

test("probe is 200 only when both destinations answer 2xx", async () => {
  const llm = await serve(200);
  const api = await serve(200);
  try {
    const [status, body] = await probe({ llmURL: llm.url, apiURL: api.url, headers: {} });
    assert.equal(status, 200);
    assert.equal(body.llm.status, 200);
    assert.equal(body.api.status, 200);
  } finally {
    llm.close();
    api.close();
  }
});

test("probe is not 200 when the API answers 404, even if the LLM answers 200", async () => {
  const llm = await serve(200);
  const api = await serve(404);
  try {
    const [status, body] = await probe({ llmURL: llm.url, apiURL: api.url, headers: {} });
    assert.notEqual(status, 200, "a 404 from Gin is a failure, not a success");
    assert.equal(body.api.status, 404);
  } finally {
    llm.close();
    api.close();
  }
});

test("probe is not 200 when the LLM answers 401, even if the API answers 200", async () => {
  const llm = await serve(401);
  const api = await serve(200);
  try {
    const [status, body] = await probe({ llmURL: llm.url, apiURL: api.url, headers: {} });
    assert.notEqual(status, 200, "an unauthenticated LLM is a failure, not a success");
    assert.equal(body.llm.status, 401);
  } finally {
    llm.close();
    api.close();
  }
});

test("probe is not 200 when a destination is unreachable", async () => {
  const api = await serve(200);
  try {
    const [status, body] = await probe({ llmURL: "http://127.0.0.1:1/", apiURL: api.url, headers: {} });
    assert.notEqual(status, 200);
    // Node reports the cause differently per version; only "no 2xx" matters here.
    assert.equal(body.llm.status, undefined);
    assert.ok(body.llm.error, "the failure must be reported, not swallowed");
  } finally {
    api.close();
  }
});

test("probe is not 200 when a destination is not configured", async () => {
  const api = await serve(200);
  try {
    const [status, body] = await probe({ llmURL: "", apiURL: api.url, headers: {} });
    assert.notEqual(status, 200, "an unconfigured destination must not pass silently");
    assert.equal(body.llm.error, "not configured");
  } finally {
    api.close();
  }
});
