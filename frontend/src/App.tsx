import { useState } from 'react'

function App() {
  const [count, setCount] = useState(0)

  return (
    &lt;div className=&quot;min-h-screen bg-gray-900 text-white p-8&quot;&gt;
      &lt;h1 className=&quot;text-4xl font-bold mb-8&quot;&gt;OpenChat&lt;/h1&gt;
      &lt;p&gt;Discord Alternative - Coming Soon&lt;/p&gt;
      &lt;div className=&quot;mt-4&quot;&gt;
        &lt;button 
          className=&quot;px-4 py-2 bg-blue-600 rounded hover:bg-blue-700&quot;
          onClick={() =&gt; setCount((count) =&gt; count + 1)}
        &gt;
          Count: {count}
        &lt;/button&gt;
      &lt;/div&gt;
    &lt;/div&gt;
  )
}

export default App
