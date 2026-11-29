import { ResendVerification } from "./ResendVerification";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { useMutation } from "@tanstack/react-query";
import { requestError } from "../../shared/http";
import { verifyEmail } from "./api";

export function VerifyEmail() {
  const { hash } = useLocation();
  const navigate = useNavigate();
  const action = useMutation({
    mutationFn: () => verifyEmail(hash.slice(1)),
    onSuccess: () => navigate("/verify", { replace: true }),
  });
  return (
    <>
      <h1 className="account-title">Verify your email</h1>
      {action.isSuccess ? (
        <p role="status">Email verified. You can now sign in.</p>
      ) : !hash ? (
        <ResendVerification />
      ) : (
        <>
          <p className="mb-4">
            Confirm your email address to activate your sender account.
          </p>
          {action.isError && (
            <p className="text-red-800" role="alert">
              {requestError(action.error)}
            </p>
          )}
          <button
            className="account-button"
            disabled={action.isPending}
            onClick={() => action.mutate()}
          >
            Verify email
          </button>
          {action.isError && <ResendVerification />}
        </>
      )}
      <Link className="account-link" to="/login">
        Back to sign in
      </Link>
    </>
  );
}
