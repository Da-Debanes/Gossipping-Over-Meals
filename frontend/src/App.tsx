import './App.css'
import { useEffect, useState } from 'react'
import type { Topic } from './types.ts'


function App() {
  const [topics, setTopics] = useState<Topic[]>([])

  useEffect(() => {
    fetch("http://localhost:8000/topics")
      .then(response => response.json())
      .then(data => setTopics(data))
  }, [])

  return (
    <>
      <h1>Gossipping Over Meals</h1>
      <h2>Topics</h2>
      <ul>
      {topics.map(t => <li key={t.id}>
                          <strong> { t.name } </strong> 
                          <p> { t.description } </p>
                        </li>)}
      </ul>
    </>
  )
}

export default App
