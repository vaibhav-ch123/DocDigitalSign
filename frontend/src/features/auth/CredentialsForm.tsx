import { ResendVerification } from "./ResendVerification";
import { Link } from "react-router-dom";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { requestError } from "../../shared/http";
import { submitCredentials } from "./api";

export function CredentialsForm({ mode }: { mode: "login" | "register" }) {
  const client = useQueryClient();
  const register = mode === "register";
  const title = register ? "Create your account" : "Sign in";
  const action = useMutation({
    mutationFn: (form: FormData) => submitCredentials(mode, form),
    onSuccess: () => {
      if (!register) return client.invalidateQueries({ queryKey: ["sender"] });
    },
  });

  return (
    <>
      <h1 className="account-title">{title}</h1>
      {register && action.isSuccess ? (
        <>
          <p role="status">
            Check your inbox for the verification link if this email is new.
          </p>
          <ResendVerification email={String(action.variables.get("email"))} />
        </>
      ) : (
        <form
          className="grid gap-4"
          onSubmit={(event) => {
            event.preventDefault();
            action.mutate(new FormData(event.currentTarget));
          }}
        >
          {register && (
            <label className="grid gap-2">
              Name
              <input
                className="account-input"
                name="name"
                autoComplete="name"
                required
              />
            </label>
          )}
          <label className="grid gap-2">
            Email
            <input
              className="account-input"
              type="email"
              name="email"
              autoComplete="email"
              required
            />
          </label>
          <label className="grid gap-2">
            Password
            <input
              className="account-input"
              type="password"
              name="password"
              minLength={register ? 8 : undefined}
              autoComplete={register ? "new-password" : "current-password"}
              required
            />
          </label>
          {action.isError && (
            <p className="text-red-800" role="alert">
              {requestError(action.error)}
            </p>
          )}
          <button className="account-button" disabled={action.isPending}>
            {action.isPending ? "Please wait…" : title}
          </button>
        </form>
      )}
      {register ? (
        <Link className="account-link" to="/login">
          Back to sign in
        </Link>
      ) : (
        <nav className="account-options" aria-label="Account options">
          <Link className="account-link" to="/verify">
            Resend verification email
          </Link>
          <Link className="account-link" to="/register">
            Create an account
          </Link>
        </nav>
      )}
    </>
  );
}
