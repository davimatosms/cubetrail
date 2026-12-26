import { Smartphone } from "lucide-react";
import { useState } from "react";
import { useCreatePairingCode, useCreatePairingQR, usePhoneAccess, useRemovePhone, useSetPhoneAccess, useSetPhoneRelay } from "../../api/phones";
import type { PairingQR, PhoneAccess } from "../../domain/phone";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { CardRow, CardSection } from "../../shared/ui/Card";
import { Switch } from "../../shared/ui/Switch";
import { TextField } from "../../shared/ui/TextField";

export function PhoneSection() {
  const [isPairing, setIsPairing] = useState(false);
  const { data: access, error } = usePhoneAccess(({ relay }) => isPairing || (relay.address !== "" && !relay.connected));
  const removePhone = useRemovePhone();
  if (!access) return error ? <ErrorNotice error={error} /> : null;

  return (
    <CardSection title="Phone" note="Talk to your agents and answer their requests from your phone. It works from anywhere while this computer is on and CubeTrail is open.">
      <RelayRow access={access} onPair={() => setIsPairing(true)} />
      {access.phones.map((phone) => (
        <CardRow key={phone.id} title={phone.name} isConnected={phone.connected} description={phone.connected ? "Connected" : `Paired on ${new Date(phone.created_at).toLocaleDateString("en")}`}>
          <Button variant="secondary" aria-label={`Remove ${phone.name}`} disabled={removePhone.isPending} onClick={() => removePhone.mutate(phone.id)}>
            Remove
          </Button>
        </CardRow>
      ))}
      {removePhone.error && <Failure error={removePhone.error} />}
      <TailscaleRow host={access.host} onPair={() => setIsPairing(true)} />
    </CardSection>
  );
}

function RelayRow({ access: { relay }, onPair }: { access: PhoneAccess; onPair: () => void }) {
  const setRelay = useSetPhoneRelay();
  const code = useCreatePairingQR();
  const [address, setAddress] = useState("");

  if (!relay.address) {
    return (
      <form
        className="flex flex-wrap items-end gap-3 py-3"
        onSubmit={(event) => {
          event.preventDefault();
          setRelay.mutate(address);
        }}
      >
        <TextField
          label="Relay address"
          type="url"
          placeholder="https://phone.example.com"
          className="min-w-60 flex-1"
          value={address}
          onChange={(event) => setAddress(event.target.value)}
          error={setRelay.error?.message}
          hint="The server that passes your encrypted messages along. It cannot read them."
        />
        <Button type="submit" variant="secondary" disabled={!address.trim() || setRelay.isPending}>
          Connect
        </Button>
      </form>
    );
  }
  return (
    <>
      <CardRow Icon={Smartphone} title="Pair by QR code" isConnected={relay.connected} description={relay.connected ? relay.address : `Connecting to ${relay.address}`}>
        <Button
          variant="secondary"
          disabled={setRelay.isPending}
          onClick={() => {
            code.reset();
            setRelay.mutate("");
          }}
        >
          Turn off
        </Button>
      </CardRow>
      <div className="flex flex-wrap items-center gap-6 py-3">
        {code.data && <QRCode code={code.data} />}
        <div className="min-w-48 flex-1 text-detail text-ink-muted">
          <p>Point the camera of your phone at the code. Nothing to install. It works once, for 5 minutes.</p>
          <p className="mt-2">Your messages travel encrypted. The server between them cannot read them.</p>
          <Button variant="secondary" className="mt-4" disabled={!relay.connected || code.isPending} onClick={() => code.mutate(undefined, { onSuccess: onPair })}>
            {code.data ? "New code" : "Show QR code"}
          </Button>
        </div>
      </div>
      {(code.error ?? setRelay.error) && <Failure error={code.error ?? setRelay.error} />}
    </>
  );
}

/** Preto sobre branco e com margem, que é o que as câmeras esperam. */
function QRCode({ code: { rows } }: { code: PairingQR }) {
  const margin = 4;
  const size = rows.length + margin * 2;
  const path = rows.flatMap((row, y) => [...row].map((module, x) => (module === "1" ? `M${x + margin} ${y + margin}h1v1h-1z` : ""))).join("");
  return (
    <svg role="img" aria-label="QR code to pair a phone" viewBox={`0 0 ${size} ${size}`} shapeRendering="crispEdges" className="size-65 rounded-card bg-white">
      <path d={path} fill="#000" />
    </svg>
  );
}

function TailscaleRow({ host, onPair }: { host: string; onPair: () => void }) {
  const pairing = useCreatePairingCode();
  const setAccess = useSetPhoneAccess();
  const isOn = host !== "";
  const failure = setAccess.error ?? pairing.error;
  return (
    <>
      <CardRow title="Use Tailscale instead" description={isOn ? host : "Your own private network. Install Tailscale on this computer and on the phone."}>
        <Switch
          label="Use Tailscale instead"
          isOn={isOn}
          disabled={setAccess.isPending}
          onChange={(enabled) => {
            pairing.reset();
            setAccess.mutate(enabled);
          }}
        />
      </CardRow>
      {isOn && (
        <div className="py-3">
          {pairing.data && (
            <div role="status" className="mb-3">
              <p className="text-detail text-ink-muted">On the phone, open this address and enter the code. It works once, for 5 minutes.</p>
              <p className="mt-2 font-mono text-detail wrap-anywhere">{pairing.data.url}</p>
              <p className="mt-1 font-mono text-page font-semibold tracking-widest">{pairing.data.code}</p>
            </div>
          )}
          <Button variant="secondary" disabled={pairing.isPending} onClick={() => pairing.mutate(undefined, { onSuccess: onPair })}>
            {pairing.data ? "New code" : "Pair a phone"}
          </Button>
        </div>
      )}
      {failure && <Failure error={failure} />}
    </>
  );
}

function Failure({ error }: { error: unknown }) {
  return (
    <div className="py-3">
      <ErrorNotice error={error} />
    </div>
  );
}
