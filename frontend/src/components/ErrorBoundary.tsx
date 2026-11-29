import { Component, type ErrorInfo, type ReactNode } from 'react'

interface Props {
  children: ReactNode
}

interface State {
  error: Error | null
}

export class ErrorBoundary extends Component<Props, State> {
  state: State = { error: null }

  static getDerivedStateFromError(error: Error): State {
    return { error }
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error('DevLens UI error:', error, info)
  }

  render() {
    if (this.state.error) {
      return (
        <div className="flex h-full items-center justify-center bg-ink p-6">
          <div className="max-w-md rounded-lg border border-edge bg-panel p-6 text-center">
            <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-md border border-red-400/30 bg-red-400/10">
              <span className="font-mono text-xl text-red-400">!</span>
            </div>
            <h2 className="mt-4 font-mono text-sm text-code">Something went wrong</h2>
            <p className="mt-2 text-xs leading-relaxed text-muted">
              The interface hit an unexpected error. Your analysis results are safe — try reloading.
            </p>
            <button
              onClick={() => this.setState({ error: null })}
              className="mt-4 rounded-md border border-edge px-4 py-1.5 font-mono text-xs text-muted transition hover:border-teal hover:text-teal"
            >
              try again
            </button>
          </div>
        </div>
      )
    }
    return this.props.children
  }
}
