import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { RouterProvider } from 'react-router-dom'
import './index.css'
import { buatRouter } from './routes/router'
import { pasangKlienAuth } from './stores/auth'

pasangKlienAuth()

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <RouterProvider router={buatRouter()} />
  </StrictMode>,
)
