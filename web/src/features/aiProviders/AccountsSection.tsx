import { MessageCircle, SquareTerminal } from "lucide-react";
import { useChatGPT, useClaudeCode, useProviderAction, type ChatGPTStatus, type ClaudeCodeStatus } from "../../api/aiProviders";
import { request } from "../../api/client";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { CardRow, CardSection } from "../../shared/ui/Card";

export function AccountsSection() {
  return (
    <CardSection title="Suas contas" note="O login acontece na página de cada empresa. O CubeTrail não vê sua senha.">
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
      <CardRow Icon={SquareTerminal} title="Claude Code" description={status ? describeClaudeCode(status) : "Verificando"} isConnected={status?.signed_in}>
        {status && !status.installed && <Button onClick={() => install.mutate()}>Instalar</Button>}
        {status?.installed && !status.signed_in && (
          <Button onClick={() => login.mutate()} disabled={login.isPending}>
            Abrir login
          </Button>
        )}
      </CardRow>
      {failure && <RowError error={failure} />}
    </div>
  );
}

function describeClaudeCode({ installed, signed_in, plan }: ClaudeCodeStatus): string {
  if (!installed) return "Não instalado neste computador";
  if (!signed_in) return "Instalado, falta entrar na sua conta";
  return plan ? `Conectado, usa seu plano Claude ${plan.charAt(0).toUpperCase()}${plan.slice(1)}` : "Conectado";
}

export function ChatGPTRow() {
  const { data: status, error } = useChatGPT();
  const login = useProviderAction((otherAccount: boolean) => request("POST", "/chatgpt/login", { other_account: otherAccount }));
  const cancel = useProviderAction(() => request("POST", "/chatgpt/login/cancel"));
  const logout = useProviderAction(() => request("POST", "/chatgpt/logout"));
  const failure = error ?? login.error ?? cancel.error ?? logout.error;

  return (
    <div>
      <CardRow Icon={MessageCircle} title="ChatGPT" description={status ? describeChatGPT(status) : "Verificando"} isConnected={status?.signed_in && status.plan_allowed}>
        {status?.signing_in && (
          <Button variant="secondary" onClick={() => cancel.mutate()}>
            Cancelar
          </Button>
        )}
        {status && !status.signing_in && !status.signed_in && (
          <Button onClick={() => login.mutate(false)} disabled={login.isPending}>
            Entrar com ChatGPT
          </Button>
        )}
        {status && !status.signing_in && status.signed_in && (
          <>
            <Button variant="secondary" onClick={() => login.mutate(true)}>
              Trocar conta
            </Button>
            <Button variant="secondary" onClick={() => logout.mutate()} disabled={logout.isPending}>
              Sair
            </Button>
          </>
        )}
      </CardRow>
      {status?.signed_in && (
        <p className="pb-3 pl-13 text-[13px]">
          <a href={status.usage_page} target="_blank" rel="noreferrer" className="text-ink-muted underline underline-offset-2 hover:text-ink">
            Ver e limitar o uso do plano
          </a>
        </p>
      )}
      {(failure ?? status?.login_error) && <RowError error={failure ?? new Error(status?.login_error)} />}
    </div>
  );
}

function describeChatGPT({ signed_in, signing_in, plan_allowed, email }: ChatGPTStatus): string {
  if (signing_in) return "Termine o login no navegador";
  if (!signed_in) return "Use seu plano do ChatGPT";
  if (!plan_allowed) return "Conectado, mas este plano não pode ser usado em outros apps";
  return email ? `Conectado como ${email}` : "Conectado";
}

function RowError({ error }: { error: unknown }) {
  return (
    <div className="pb-3">
      <ErrorNotice error={error} />
    </div>
  );
}
