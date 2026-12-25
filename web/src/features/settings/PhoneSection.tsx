import { Smartphone } from "lucide-react";
import { useCreatePairingCode, usePhoneAccess, useRemovePhone, useSetPhoneAccess } from "../../api/phones";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { CardRow, CardSection } from "../../shared/ui/Card";
import { Switch } from "../../shared/ui/Switch";

export function PhoneSection() {
  const pairing = useCreatePairingCode();
  const { data: access, error } = usePhoneAccess(pairing.isSuccess);
  const setAccess = useSetPhoneAccess();
  const removePhone = useRemovePhone();
  if (!access) return error ? <ErrorNotice error={error} /> : null;
  const isOn = access.host !== "";
  const failure = setAccess.error ?? pairing.error ?? removePhone.error;

  return (
    <CardSection
      title="Phone"
      note="Talk to your agents and answer their requests from your phone. Install Tailscale on this computer and on the phone, with the same account. Only your own devices reach CubeTrail, and nothing opens to the internet. This computer must be on."
    >
      <CardRow Icon={Smartphone} title="Access from my phone" description={isOn ? access.host : "Off"}>
        <Switch
          label="Access from my phone"
          isOn={isOn}
          disabled={setAccess.isPending}
          onChange={(enabled) => {
            pairing.reset();
            setAccess.mutate(enabled);
          }}
        />
      </CardRow>
      {access.phones.map((phone) => (
        <CardRow key={phone.id} title={phone.name} description={`Paired on ${new Date(phone.created_at).toLocaleDateString("en")}`}>
          <Button variant="secondary" aria-label={`Remove ${phone.name}`} disabled={removePhone.isPending} onClick={() => removePhone.mutate(phone.id)}>
            Remove
          </Button>
        </CardRow>
      ))}
      {isOn && (
        <div className="py-3">
          {pairing.data && (
            <div role="status" className="mb-3">
              <p className="text-[13px] text-ink-muted">On the phone, open this address and enter the code. It works once, for 5 minutes.</p>
              <p className="mt-2 font-mono text-[13px] wrap-anywhere">{pairing.data.url}</p>
              <p className="mt-1 font-mono text-2xl font-semibold tracking-widest">{pairing.data.code}</p>
            </div>
          )}
          <Button variant="secondary" disabled={pairing.isPending} onClick={() => pairing.mutate()}>
            {pairing.data ? "New code" : "Pair a phone"}
          </Button>
        </div>
      )}
      {failure && (
        <div className="py-3">
          <ErrorNotice error={failure} />
        </div>
      )}
    </CardSection>
  );
}
