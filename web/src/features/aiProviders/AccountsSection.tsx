import { MessageCircle, SquareTerminal } from "lucide-react";
import { useChatGPT, useClaudeCode, useProviderAction, type ChatGPTStatus, type ClaudeCodeStatus } from "../../api/aiProviders";
import { request } from "../../api/client";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { CardRow, CardSection } from "../../shared/ui/Card";

export function AccountsSection() {
  return (
    <CardSection title="Your accounts" note="You sign in on each company's own page. CubeTrail never sees your password.">
      <ClaudeCodeRow />
      <ChatGPTRow />
    </CardSection>
  );
}

export function ClaudeCodeRow() {
  const { data: status, error } = useClaudeCode();
  const install = useProviderAction(() => request("POST", "/claude-code/install"));
  const login = useProviderAction(() => request("POST", "/claude-code/login"));
  const failure = error ?? install.error ?? login.error;

  return (
    <div>
      <CardRow Icon={SquareTerminal} title="Claude Code" description={status ? describeClaudeCode(status) : "Checking"} isConnected={status?.signed_in}>
        {status && !status.installed && <Button onClick={() => install.mutate()}>Install</Button>}
        {status?.installed && !status.signed_in && (
          <Button onClick={() => login.mutate()} disabled={login.isPending}>
            Open sign-in
          </Button>
        )}
      </CardRow>
      {failure && <RowError error={failure} />}
    </div>
  );
}

function describeClaudeCode({ installed, signed_in, plan }: ClaudeCodeStatus): string {
  if (!installed) return "Not installed on this computer";
  if (!signed_in) return "Installed, but not signed in yet";
  return plan ? `Connected, uses your Claude ${plan.charAt(0).toUpperCase()}${plan.slice(1)} plan` : "Connected";
}

export function ChatGPTRow() {
  const { data: status, error } = useChatGPT();
  const login = useProviderAction((otherAccount: boolean) => request("POST", "/chatgpt/login", { other_account: otherAccount }));
  const cancel = useProviderAction(() => request("POST", "/chatgpt/login/cancel"));
  const logout = useProviderAction(() => request("POST", "/chatgpt/logout"));
  const failure = error ?? login.error ?? cancel.error ?? logout.error;

  return (
    <div>
      <CardRow Icon={MessageCircle} title="ChatGPT" description={status ? describeChatGPT(status) : "Checking"} isConnected={status?.signed_in && status.plan_allowed}>
        {status?.signing_in && (
          <Button variant="secondary" onClick={() => cancel.mutate()}>
            Cancel
          </Button>
        )}
        {status && !status.signing_in && !status.signed_in && (
          <Button variant="secondary" aria-label="Sign in with ChatGPT" onClick={() => login.mutate(false)} disabled={login.isPending}>
            Sign in
          </Button>
        )}
        {status && !status.signing_in && status.signed_in && (
          <>
            <Button variant="secondary" onClick={() => login.mutate(true)}>
              Switch account
            </Button>
            <Button variant="secondary" onClick={() => logout.mutate()} disabled={logout.isPending}>
              Sign out
            </Button>
          </>
        )}
      </CardRow>
      {status?.signed_in && (
        <p className="pb-3 pl-13 text-detail">
          <a href={status.usage_page} target="_blank" rel="noreferrer" className="text-ink-muted underline underline-offset-2 hover:text-ink">
            View and limit plan usage
          </a>
        </p>
      )}
      {(failure ?? status?.login_error) && <RowError error={failure ?? new Error(status?.login_error)} />}
    </div>
  );
}

function describeChatGPT({ signed_in, signing_in, plan_allowed, email }: ChatGPTStatus): string {
  if (signing_in) return "Finish sign-in in your browser";
  if (!signed_in) return "Use your ChatGPT plan";
  if (!plan_allowed) return "Connected, but this plan can't be used in other apps";
  return email ? `Connected as ${email}` : "Connected";
}

function RowError({ error }: { error: unknown }) {
  return (
    <div className="pb-3">
      <ErrorNotice error={error} />
    </div>
  );
}
