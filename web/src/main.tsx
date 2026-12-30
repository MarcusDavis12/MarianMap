import { QueryClientProvider } from '@tanstack/react-query'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { ApiProvider } from './api/ApiProvider'
import { defaultClient } from './api/defaultClient'
import '@fontsource-variable/alegreya'
// Global styles first, so component styles imported by App can override them.
import './index.css'
import App from './App.tsx'
import { createQueryClient } from './queryClient'

const queryClient = createQueryClient()

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <ApiProvider client={defaultClient}>
        <App />
      </ApiProvider>
    </QueryClientProvider>
  </StrictMode>,
)
