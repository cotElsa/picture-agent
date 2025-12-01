import { useState } from 'react'
import { GenerateResponse } from './types'

function App() {
  const [desc, setDesc] = useState('')
  const [loading, setLoading] = useState(false)
  const [result, setResult] = useState<GenerateResponse | null>(null)

  const handleGenerate = async () => {
    setLoading(true)
    try {
      const res = await fetch('/api/generate', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ description: desc })
      })
      const data = await res.json()
      setResult(data)
    } catch (e) {
      alert("Error generating image")
    } finally {
      setLoading(false)
    }
  }

  return (
    <div style={{ maxWidth: '1000px', margin: '0 auto', padding: '20px', fontFamily: 'Arial' }}>
      <h1>电商主图生成 Agent</h1>
      
      <div style={{ display: 'flex', gap: '20px' }}>
        {/* 左侧输入 */}
        <div style={{ flex: 1 }}>
          <h3>1. 输入需求</h3>
          <textarea 
            value={desc}
            onChange={e => setDesc(e.target.value)}
            placeholder="例如：健美创研口红，粉色背景，买一送一..."
            style={{ width: '100%', height: '100px', padding: '10px' }}
          />
          <button 
            onClick={handleGenerate} 
            disabled={loading}
            style={{ marginTop: '10px', padding: '10px 20px', background: '#007bff', color: '#fff', border: 'none', cursor: 'pointer' }}
          >
            {loading ? '生成中...' : '开始生成'}
          </button>
        </div>

        {/* 右侧展示 */}
        <div style={{ flex: 1, background: '#f9f9f9', padding: '20px', borderRadius: '8px' }}>
          <h3>2. 生成结果</h3>
          {result ? (
            <div>
              <p><strong>使用模板:</strong> {result.used_layout}</p>
              <img src={result.image_url} style={{ maxWidth: '100%', border: '1px solid #ddd' }} />
              <div style={{ marginTop: '10px', fontSize: '12px', color: '#666' }}>
                <strong>构建的 Prompt:</strong>
                <p>{result.final_prompt}</p>
              </div>
            </div>
          ) : (
            <p style={{ color: '#ccc' }}>等待生成...</p>
          )}
        </div>
      </div>
    </div>
  )
}

export default App