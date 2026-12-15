import { useState } from 'react'
import './App.css'

async function request(path, options) {
  const res = await fetch(path, {
    headers: { 'Content-Type': 'application/json', ...(options?.headers || {}) },
    ...options,
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    throw new Error(data.error || `Error ${res.status}`)
  }
  return data
}

function formatCents(cents) {
  if (typeof cents !== 'number' || Number.isNaN(cents)) return '—'
  return new Intl.NumberFormat('es-CO', {
    style: 'currency',
    currency: 'COP',
    minimumFractionDigits: 2,
  }).format(cents / 100)
}

function IconWallet() {
  return (
    <svg viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path
        d="M4 9.5h16v8A2.5 2.5 0 0 1 17.5 20h-11A2.5 2.5 0 0 1 4 17.5v-8Z"
        stroke="currentColor"
        strokeWidth="1.7"
      />
      <path
        d="M4 9.5V8a3 3 0 0 1 3-3h10a3 3 0 0 1 3 3v1.5"
        stroke="currentColor"
        strokeWidth="1.7"
      />
      <circle cx="16.5" cy="13.5" r="1.25" fill="currentColor" />
    </svg>
  )
}

function IconPlus() {
  return (
    <svg viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path
        d="M12 5v14M5 12h14"
        stroke="currentColor"
        strokeWidth="1.8"
        strokeLinecap="round"
      />
    </svg>
  )
}

function IconSearch() {
  return (
    <svg viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <circle cx="11" cy="11" r="6.5" stroke="currentColor" strokeWidth="1.8" />
      <path
        d="M16.5 16.5 20 20"
        stroke="currentColor"
        strokeWidth="1.8"
        strokeLinecap="round"
      />
    </svg>
  )
}

function IconTransfer() {
  return (
    <svg viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path
        d="M7 7h11l-2.5-2.5M18 17H7l2.5 2.5"
        stroke="currentColor"
        strokeWidth="1.8"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  )
}

function Feedback({ result, error, emptyLabel, kind }) {
  if (error) {
    return (
      <div className="alert alert-error" role="alert">
        <span className="alert-label">Error</span>
        <p className="alert-message">{error}</p>
      </div>
    )
  }

  if (result) {
    return (
      <div className="alert alert-success" role="status">
        <span className="alert-label">
          {kind === 'transfer' ? 'Transferencia creada' : 'Operación exitosa'}
        </span>
        <ul className="result-grid">
          {kind === 'account' && (
            <>
              <li className="result-row">
                <span className="result-key">ID</span>
                <span className="result-value mono">{result.id}</span>
              </li>
              <li className="result-row">
                <span className="result-key">Titular</span>
                <span className="result-value">{result.owner}</span>
              </li>
              <li className="result-row">
                <span className="result-key">Saldo</span>
                <span className="result-value money">
                  {formatCents(result.balance)}
                </span>
              </li>
            </>
          )}
          {kind === 'transfer' && (
            <>
              <li className="result-row">
                <span className="result-key">ID</span>
                <span className="result-value mono">{result.id}</span>
              </li>
              <li className="result-row">
                <span className="result-key">Origen</span>
                <span className="result-value mono">{result.from_account_id}</span>
              </li>
              <li className="result-row">
                <span className="result-key">Destino</span>
                <span className="result-value mono">{result.to_account_id}</span>
              </li>
              <li className="result-row">
                <span className="result-key">Monto</span>
                <span className="result-value money">
                  {formatCents(result.amount)}
                </span>
              </li>
              <li className="result-row">
                <span className="result-key">Fecha</span>
                <span className="result-value">
                  {result.created_at
                    ? new Date(result.created_at).toLocaleString('es-CO')
                    : '—'}
                </span>
              </li>
            </>
          )}
        </ul>
      </div>
    )
  }

  return (
    <div className="feedback-empty">
      <span className="feedback-empty-mark" aria-hidden="true" />
      <span>{emptyLabel}</span>
    </div>
  )
}

function App() {
  const [createOwner, setCreateOwner] = useState('')
  const [createBalance, setCreateBalance] = useState('10000')
  const [createLoading, setCreateLoading] = useState(false)
  const [createResult, setCreateResult] = useState(null)
  const [createError, setCreateError] = useState('')

  const [accountId, setAccountId] = useState('')
  const [getLoading, setGetLoading] = useState(false)
  const [getResult, setGetResult] = useState(null)
  const [getError, setGetError] = useState('')

  const [fromId, setFromId] = useState('')
  const [toId, setToId] = useState('')
  const [amount, setAmount] = useState('2500')
  const [transferLoading, setTransferLoading] = useState(false)
  const [transferResult, setTransferResult] = useState(null)
  const [transferError, setTransferError] = useState('')

  async function handleCreate(e) {
    e.preventDefault()
    setCreateLoading(true)
    setCreateResult(null)
    setCreateError('')
    try {
      const data = await request('/accounts', {
        method: 'POST',
        body: JSON.stringify({
          owner: createOwner,
          initial_balance: Number(createBalance),
        }),
      })
      setCreateResult(data)
    } catch (err) {
      setCreateError(err.message)
    } finally {
      setCreateLoading(false)
    }
  }

  async function handleGet(e) {
    e.preventDefault()
    setGetLoading(true)
    setGetResult(null)
    setGetError('')
    try {
      const data = await request(`/accounts/${encodeURIComponent(accountId)}`)
      setGetResult(data)
    } catch (err) {
      setGetError(err.message)
    } finally {
      setGetLoading(false)
    }
  }

  async function handleTransfer(e) {
    e.preventDefault()
    setTransferLoading(true)
    setTransferResult(null)
    setTransferError('')
    try {
      const data = await request('/transfers', {
        method: 'POST',
        body: JSON.stringify({
          from_account_id: fromId,
          to_account_id: toId,
          amount: Number(amount),
        }),
      })
      setTransferResult(data)
    } catch (err) {
      setTransferError(err.message)
    } finally {
      setTransferLoading(false)
    }
  }

  return (
    <main className="app">
      <header className="hero">
        <div className="brand">
          <div className="brand-mark">
            <IconWallet />
          </div>
          <div className="brand-copy">
            <h1 className="brand-name">Ledger</h1>
            <p className="brand-tagline">
              Crea cuentas, consulta saldos y mueve dinero con precisión en
              centavos.
            </p>
          </div>
        </div>
        <div className="hero-meta">
          <span className="chip">
            <span className="chip-dot" />
            API en vivo
          </span>
          <span className="chip">Montos en centavos</span>
        </div>
      </header>

      <div className="ops">
        <section className="panel" aria-labelledby="create-title">
          <div className="panel-header">
            <div className="panel-icon">
              <IconPlus />
            </div>
            <div>
              <h2 id="create-title" className="panel-title">
                Crear cuenta
              </h2>
              <p className="panel-desc">
                Registra un titular y un saldo inicial en centavos.
              </p>
            </div>
          </div>

          <form className="form" onSubmit={handleCreate}>
            <label className="field">
              <span className="field-label">Titular</span>
              <input
                className="input"
                value={createOwner}
                onChange={(e) => setCreateOwner(e.target.value)}
                placeholder="Ana García"
                autoComplete="name"
                required
                disabled={createLoading}
              />
            </label>
            <label className="field">
              <span className="field-label">
                Saldo inicial{' '}
                <span className="field-hint">(centavos)</span>
              </span>
              <input
                className="input"
                type="number"
                value={createBalance}
                onChange={(e) => setCreateBalance(e.target.value)}
                min="0"
                step="1"
                required
                disabled={createLoading}
              />
            </label>
            <button
              className="btn btn-primary"
              type="submit"
              disabled={createLoading}
              aria-busy={createLoading}
            >
              {createLoading ? (
                <>
                  <span className="spinner" aria-hidden="true" />
                  Creando…
                </>
              ) : (
                'Crear cuenta'
              )}
            </button>
          </form>

          <div className="feedback">
            <Feedback
              kind="account"
              result={createResult}
              error={createError}
              emptyLabel="El resultado de la creación aparecerá aquí."
            />
          </div>
        </section>

        <section className="panel" aria-labelledby="get-title">
          <div className="panel-header">
            <div className="panel-icon">
              <IconSearch />
            </div>
            <div>
              <h2 id="get-title" className="panel-title">
                Consultar cuenta
              </h2>
              <p className="panel-desc">
                Busca una cuenta por su identificador.
              </p>
            </div>
          </div>

          <form className="form" onSubmit={handleGet}>
            <label className="field">
              <span className="field-label">ID de cuenta</span>
              <input
                className="input"
                value={accountId}
                onChange={(e) => setAccountId(e.target.value)}
                placeholder="acc_1"
                required
                disabled={getLoading}
              />
            </label>
            <button
              className="btn btn-primary"
              type="submit"
              disabled={getLoading}
              aria-busy={getLoading}
            >
              {getLoading ? (
                <>
                  <span className="spinner" aria-hidden="true" />
                  Consultando…
                </>
              ) : (
                'Consultar'
              )}
            </button>
          </form>

          <div className="feedback">
            <Feedback
              kind="account"
              result={getResult}
              error={getError}
              emptyLabel="Ingresa un ID para ver el saldo."
            />
          </div>
        </section>

        <section className="panel" aria-labelledby="transfer-title">
          <div className="panel-header">
            <div className="panel-icon">
              <IconTransfer />
            </div>
            <div>
              <h2 id="transfer-title" className="panel-title">
                Transferir
              </h2>
              <p className="panel-desc">
                Mueve fondos entre dos cuentas existentes.
              </p>
            </div>
          </div>

          <form className="form" onSubmit={handleTransfer}>
            <div className="field-row">
              <label className="field">
                <span className="field-label">Origen</span>
                <input
                  className="input"
                  value={fromId}
                  onChange={(e) => setFromId(e.target.value)}
                  placeholder="acc_1"
                  required
                  disabled={transferLoading}
                />
              </label>
              <label className="field">
                <span className="field-label">Destino</span>
                <input
                  className="input"
                  value={toId}
                  onChange={(e) => setToId(e.target.value)}
                  placeholder="acc_2"
                  required
                  disabled={transferLoading}
                />
              </label>
            </div>
            <label className="field">
              <span className="field-label">
                Monto <span className="field-hint">(centavos)</span>
              </span>
              <input
                className="input"
                type="number"
                value={amount}
                onChange={(e) => setAmount(e.target.value)}
                min="1"
                step="1"
                required
                disabled={transferLoading}
              />
            </label>
            <button
              className="btn btn-primary"
              type="submit"
              disabled={transferLoading}
              aria-busy={transferLoading}
            >
              {transferLoading ? (
                <>
                  <span className="spinner" aria-hidden="true" />
                  Transferiendo…
                </>
              ) : (
                'Transferir'
              )}
            </button>
          </form>

          <div className="feedback">
            <Feedback
              kind="transfer"
              result={transferResult}
              error={transferError}
              emptyLabel="La transferencia confirmada se mostrará aquí."
            />
          </div>
        </section>
      </div>
    </main>
  )
}

export default App
