<template>
  <div style="max-width:900px;margin:24px auto;font-family:system-ui">
    <h1>QR y Estadísticas</h1>
    <textarea v-model="raw" style="width:100%;height:160px;padding:8px;font-family:monospace"></textarea>
    <div style="display:flex;gap:12px;margin-top:12px">
      <button @click="submit" :disabled="loading" style="padding:8px 12px">Procesar</button>
      <span v-if="loading">Procesando...</span>
    </div>
    <div v-if="error" style="margin-top:12px;color:#b00">{{ error }}</div>
    <div v-if="data" style="margin-top:20px">
      <h2>Q</h2>
      <pre>{{ fmt(data.Q) }}</pre>
      <h2>R</h2>
      <pre>{{ fmt(data.R) }}</pre>
      <h2>Stats</h2>
      <pre>{{ data.stats }}</pre>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
const raw = ref('[[12,-51,4],[6,167,-68],[-4,24,-41]]')
const loading = ref(false)
const error = ref('')
const data = ref(null)
const fmt = x => JSON.stringify(x, null, 2)
const submit = async () => {
  error.value = ''
  data.value = null
  let matrix
  try { matrix = JSON.parse(raw.value) } catch { error.value = 'JSON inválido'; return }
  loading.value = true
  try {
    const r = await fetch(import.meta.env.VITE_GO_URL || 'http://localhost:8080/qr', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ matrix })
    })
    if (!r.ok) throw new Error('Error de API')
    data.value = await r.json()
  } catch (e) {
    error.value = e.message || 'Error'
  } finally {
    loading.value = false
  }
}
</script>

<style>
body { background:#0b0b0b; color:#eaeaea }
textarea, pre, button { background:#1a1a1a; color:#eaeaea; border:1px solid #333; border-radius:6px }
h1,h2 { color:#fff }
</style>
