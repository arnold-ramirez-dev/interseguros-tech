import express from "express"
const app = express()
app.use(express.json({ limit: "1mb" }))
app.post("/stats", (req, res) => {
  const { matrices } = req.body || {}
  if (!Array.isArray(matrices) || matrices.length === 0) {
    return res.status(400).json({ error: "matrices array required" })
  }
  let count = 0
  let sum = 0
  let min = Number.POSITIVE_INFINITY
  let max = Number.NEGATIVE_INFINITY
  const diagonal = []
  const EPS = 1e-9
  for (const m of matrices) {
    if (!m || !Array.isArray(m.data) || m.data.length === 0) continue
    const rows = m.data.length
    const cols = m.data[0].length
    for (let i = 0; i < rows; i++) {
      if (!Array.isArray(m.data[i]) || m.data[i].length !== cols) {
        return res.status(400).json({ error: "matrix must be rectangular" })
      }
      for (let j = 0; j < cols; j++) {
        const v = Number(m.data[i][j])
        if (!Number.isFinite(v)) continue
        sum += v
        count += 1
        if (v < min) min = v
        if (v > max) max = v
      }
    }
    if (rows === cols) {
      let isDiag = true
      for (let i = 0; i < rows && isDiag; i++) {
        for (let j = 0; j < cols; j++) {
          if (i !== j && Math.abs(Number(m.data[i][j])) > EPS) {
            isDiag = false
            break
          }
        }
      }
      if (isDiag) diagonal.push(m.name || "matrix")
    }
  }
  const avg = count > 0 ? sum / count : 0
  return res.json({ max, min, avg, sum, diagonalMatrices: diagonal })
})
const PORT = process.env.PORT || 3000
app.listen(PORT)
