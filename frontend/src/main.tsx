import React, { useEffect, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import { getModelInfo, streamChat, type ModelInfo } from "./chat.ts";
import "./style.css";

function App() {
  const [model, setModel] = useState<ModelInfo | null>(null);
  const [connectionError, setConnectionError] = useState(false);
  const [prompt, setPrompt] = useState("");
  const [submitted, setSubmitted] = useState("");
  const [output, setOutput] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [stopped, setStopped] = useState(false);
  const active = useRef<AbortController | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    getModelInfo(controller.signal).then(setModel).catch(() => {
      if (!controller.signal.aborted) setConnectionError(true);
    });
    return () => {
      controller.abort();
      active.current?.abort();
    };
  }, []);

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    if (!prompt.trim() || active.current || !model) return;
    const controller = new AbortController();
    active.current = controller;
    setSubmitted(prompt.trim());
    setOutput("");
    setError("");
    setStopped(false);
    setBusy(true);
    try {
      await streamChat(prompt.trim(), (delta) => setOutput((previous) => previous + delta), controller.signal);
    } catch (err) {
      if (controller.signal.aborted) {
        setStopped(true);
      } else {
        setError(err instanceof Error ? err.message : "Request failed");
      }
    } finally {
      active.current = null;
      setBusy(false);
    }
  }

  const promptBytes = new TextEncoder().encode(prompt.trim()).length;

  return (
    <div className="shell">
      <header className="header">
        <a className="brand" href="/" aria-label="Navloom home">
          <span className="mark" aria-hidden="true">N</span>
          <span>navloom<span className="brand-dot">.</span></span>
        </a>
        <div className="connection">
          <span className={`status-dot ${model ? "online" : ""}`} />
          {model ? model.name : connectionError ? "Backend offline" : "Connecting…"}
        </div>
      </header>
      <main className="workspace">
        <section className="intro">
          <p className="eyebrow">MODEL WORKSPACE</p>
          <h1>Start with an idea.</h1>
          <p>Explore a prompt with your configured model. Code execution and project editing are not enabled yet.</p>
        </section>
        {model?.mode === "mock" && <div className="notice"><strong>Demo mode</strong> · Responses are simulated locally. Configure a model to enable AI inference.</div>}
        {connectionError && <div role="alert" className="notice error">Could not connect to the Go backend. Start it on port 8080, then reload this page.</div>}
        <form className="composer" onSubmit={submit}>
          <label htmlFor="prompt">Your prompt</label>
          <textarea id="prompt" value={prompt} maxLength={16000} onChange={(event) => setPrompt(event.target.value)} placeholder="Describe the software you want to build…" rows={5} disabled={busy} />
          <div className="composer-footer">
            <span className="muted">{promptBytes.toLocaleString()} / 16,000 bytes</span>
            {busy ? <button type="button" className="secondary" onClick={() => active.current?.abort()}>Stop</button> : <button type="submit" disabled={!model || !prompt.trim() || promptBytes > 16000}>Send prompt <span aria-hidden="true">↗</span></button>}
          </div>
        </form>
        {submitted && <section className="response" aria-label="Response">
          <div className="response-header"><h2>{model?.mode === "mock" ? "Demo response" : "Model response"}</h2><span className="muted" role="status">{busy ? "Streaming…" : stopped ? "Stopped" : error ? "Failed" : "Complete"}</span></div>
          <div className="response-prompt">{submitted}</div>
          <pre className="response-text">{output || (busy ? "Waiting for response…" : "")}</pre>
          {error && <p role="alert" className="error">{error}</p>}
        </section>}
      </main>
      <footer>Local development workspace · No generated code is executed</footer>
    </div>
  );
}

createRoot(document.getElementById("root")!).render(<React.StrictMode><App /></React.StrictMode>);
