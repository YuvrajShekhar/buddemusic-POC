<script setup lang="ts">
import { ref } from 'vue'

interface Work {
  title: string
  writer: string
  iswc: string
}

interface Candidate {
  work: Work
  confidence: number
}

interface MatchResponse {
  query: string
  candidates: Candidate[]
  confidentMatch: boolean
  confidenceThreshold: number
}

const API_URL = import.meta.env.VITE_API_URL ?? (import.meta.env.DEV ? 'http://localhost:8080' : '')

const title = ref('')
const result = ref<MatchResponse | null>(null)
const loading = ref(false)
const error = ref<string | null>(null)

const examples = ['Paper Citiez', 'Glass and Gasoline', 'Low Lite', 'Some Unrelated Song']

async function checkTitle() {
  if (!title.value.trim()) return
  loading.value = true
  error.value = null
  try {
    const res = await fetch(`${API_URL}/api/match`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ title: title.value }),
    })
    if (!res.ok) throw new Error(`Request failed (${res.status})`)
    result.value = await res.json()
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Something went wrong'
  } finally {
    loading.value = false
  }
}

function useExample(example: string) {
  title.value = example
  checkTitle()
}

function pct(n: number): string {
  return `${(n * 100).toFixed(1)}%`
}
</script>

<template>
  <main class="page">
    <header class="header">
      <p class="eyebrow">BuddeMusic — demo</p>
      <h1>Title Matcher</h1>
      <p class="subtitle">
        Sub-publisher statements spell titles their own way. Type a title the way it might
        arrive on a statement, and it's matched against a small in-house catalog.
      </p>
    </header>

    <section class="search">
      <input
        v-model="title"
        class="input"
        type="text"
        placeholder="e.g. Paper Citiez"
        @keyup.enter="checkTitle"
      />
      <button class="button" :disabled="loading" @click="checkTitle">
        {{ loading ? 'Checking…' : 'Check title' }}
      </button>
    </section>

    <p class="examples">
      Try:
      <button v-for="ex in examples" :key="ex" class="chip" @click="useExample(ex)">{{ ex }}</button>
    </p>

    <p v-if="error" class="error">{{ error }}</p>

    <section v-if="result" class="results">
      <p class="verdict" :class="result.confidentMatch ? 'verdict--ok' : 'verdict--none'">
        {{ result.confidentMatch ? '✓ Confident match found' : '— No confident match' }}
        <span class="threshold">(threshold {{ pct(result.confidenceThreshold) }})</span>
      </p>

      <ul class="candidates">
        <li v-for="c in result.candidates" :key="c.work.title" class="candidate">
          <div class="candidate-info">
            <span class="candidate-title">{{ c.work.title }}</span>
            <span class="candidate-writer">{{ c.work.writer }}</span>
          </div>
          <div class="bar-track">
            <div class="bar-fill" :style="{ width: pct(c.confidence) }"></div>
          </div>
          <span class="candidate-score">{{ pct(c.confidence) }}</span>
        </li>
      </ul>
    </section>
  </main>
</template>

<style scoped>
.page {
  max-width: 640px;
  margin: 0 auto;
  padding: 3rem 1.5rem 4rem;
}

.header {
  margin-bottom: 2rem;
}

.eyebrow {
  font-family: var(--font-mono);
  font-size: 0.7rem;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--brass);
  margin: 0 0 0.5rem;
}

h1 {
  font-family: var(--font-display);
  font-weight: 600;
  font-size: 2.2rem;
  margin: 0 0 0.6rem;
}

.subtitle {
  color: var(--ink-mute);
  font-size: 0.95rem;
  line-height: 1.5;
  max-width: 52ch;
  margin: 0;
}

.search {
  display: flex;
  gap: 0.6rem;
}

.input {
  flex: 1;
  padding: 0.7rem 0.9rem;
  border: 1px solid var(--paper-dim);
  border-radius: 3px;
  font-size: 0.95rem;
  font-family: var(--font-body);
  background: #fff;
  color: var(--ink);
}

.input:focus {
  border-color: var(--brass);
  outline: none;
}

.button {
  padding: 0.7rem 1.2rem;
  background: var(--ink);
  color: var(--paper);
  border: none;
  border-radius: 3px;
  font-size: 0.9rem;
  cursor: pointer;
}

.button:disabled {
  opacity: 0.6;
  cursor: progress;
}

.examples {
  margin: 0.9rem 0 0;
  font-size: 0.82rem;
  color: var(--ink-mute);
  display: flex;
  align-items: center;
  gap: 0.4rem;
  flex-wrap: wrap;
}

.chip {
  border: 1px solid var(--paper-dim);
  background: #fff;
  border-radius: 999px;
  padding: 0.25rem 0.7rem;
  font-size: 0.78rem;
  cursor: pointer;
  color: var(--ink);
}

.chip:hover {
  border-color: var(--brass);
}

.error {
  color: var(--flag);
  font-size: 0.85rem;
}

.results {
  margin-top: 2rem;
  border-top: 2px solid var(--ink);
  padding-top: 1.25rem;
}

.verdict {
  font-family: var(--font-mono);
  font-size: 0.85rem;
  margin: 0 0 1.25rem;
}

.verdict--ok {
  color: var(--ok);
}

.verdict--none {
  color: var(--ink-mute);
}

.threshold {
  color: var(--ink-mute);
  font-weight: 400;
}

.candidates {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.9rem;
}

.candidate {
  display: grid;
  grid-template-columns: 1fr 2fr auto;
  align-items: center;
  gap: 0.9rem;
}

.candidate-info {
  display: flex;
  flex-direction: column;
}

.candidate-title {
  font-size: 0.92rem;
}

.candidate-writer {
  font-size: 0.75rem;
  color: var(--ink-mute);
}

.bar-track {
  height: 6px;
  background: var(--paper-dim);
  border-radius: 3px;
  overflow: hidden;
}

.bar-fill {
  height: 100%;
  background: var(--brass);
}

.candidate-score {
  font-family: var(--font-mono);
  font-size: 0.82rem;
  text-align: right;
  min-width: 3.5rem;
}
</style>
