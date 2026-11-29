import { useMutation } from "@tanstack/react-query";
import { requestError } from "../../shared/http";
import { resendVerification } from "./api";

export function ResendVerification({ email }: { email?: string }) {
  const action = useMutation({ mutationFn: resendVerification });

  return (
    <form
      className="mt-4 grid gap-3"
      onSubmit={(event) => {
        event.preventDefault();
        action.mutate(
          email || String(new FormData(event.currentTarget).get("email")),
        );
      }}
    >
      {email ? (
        <p>Verification email for {email}</p>
      ) : (
        <label className="grid gap-2">
          Account email
          <input
            className="account-input"
            type="email"
            name="email"
            autoComplete="email"
            required
          />
        </label>
      )}
      <p>Allow one minute between verification emails.</p>
      <button className="account-button" disabled={action.isPending}>
        Resend verification email
      </button>
      {action.isSuccess && (
        <p role="status">
          If this address needs verification, check your inbox for the latest
          link.
        </p>
      )}
      {action.isError && <p role="alert">{requestError(action.error)}</p>}
    </form>
  );
}
