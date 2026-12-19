import React from 'react'
import ReactDOM from 'react-dom/client'
import App from './App'
import './index.css'
import { loadUILanguage } from './lib/i18n'

const root = ReactDOM.createRoot(document.getElementById('root')!)
root.render(<div className="min-h-screen grid place-items-center"><div className="size-6 animate-spin rounded-full border-2 border-muted border-t-primary" /></div>)
void loadUILanguage().then(() => root.render(<React.StrictMode><App /></React.StrictMode>))
