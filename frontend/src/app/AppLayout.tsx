import type { ReactNode } from "react";
import { Link, useLocation } from "react-router-dom";

export function AppLayout({ children }: { children: ReactNode }) {
  const { pathname } = useLocation();
  const account = ["/login", "/register", "/verify", "/sign"].includes(
    pathname,
  );
  const sender =
    pathname === "/dashboard" || pathname.startsWith("/documents/");
  return (
    <div className="app-shell">
      <a
        className="skip-link"
        href="#content"
        onClick={(event) => {
          event.preventDefault();
          document.getElementById("content")?.focus();
        }}
      >
        Skip to content
      </a>
      <header className="masthead">
        <div className="masthead-inner">
          <div className="wordmark">
            <span className="brand-mark" aria-hidden="true">
              D
            </span>
            DocDigitalSign
          </div>
          {sender && (
            <Link className="workspace-link" to="/dashboard">
              Document library
            </Link>
          )}
        </div>
      </header>
      <main
        id="content"
        tabIndex={-1}
        className={account ? "account-layout" : "workspace-layout"}
      >
        {account && (
          <div className="paper-art" aria-hidden="true">
            <div className="art-sheet">
              <i />
              <i />
              <i />
              <i />
              <i />
              <b />
            </div>
          </div>
        )}
        <div className={account ? "account-panel" : "workspace-panel"}>
          {children}
        </div>
      </main>
    </div>
  );
}
