import type { AgentAccessory } from "../../domain/agent";

const DARK = "#17171B";

export function MascotAccessory({ accessory }: { accessory: AgentAccessory }) {
  switch (accessory) {
    case "none":
      return null;
    case "gradcap":
      return (
        <>
          <path d="M300 210V300C400 350 624 350 724 300V210Z" fill={DARK} />
          <path d="M512 40L880 180L512 320L144 180Z" fill={DARK} stroke={DARK} strokeWidth="24" strokeLinejoin="round" />
          <path d="M820 190V350" stroke="#FFC64A" strokeWidth="22" strokeLinecap="round" />
          <circle cx="820" cy="366" r="28" fill="#FFC64A" />
        </>
      );
    case "beret":
      return (
        <>
          <path d="M250 262C214 150 380 70 540 84C720 98 826 176 780 250C700 226 420 226 250 262Z" fill={DARK} />
          <path d="M520 92L540 34" stroke={DARK} strokeWidth="34" strokeLinecap="round" />
        </>
      );
    case "headphones":
      return (
        <>
          <path d="M168 520C150 60 874 60 856 520" fill="none" stroke={DARK} strokeWidth="60" strokeLinecap="round" />
          <rect x="106" y="440" width="120" height="230" rx="56" fill={DARK} />
          <rect x="798" y="440" width="120" height="230" rx="56" fill={DARK} />
        </>
      );
    case "glasses":
      return (
        <g fill="none" stroke={DARK} strokeWidth="34">
          <circle cx="396" cy="500" r="122" />
          <circle cx="640" cy="500" r="122" />
        </g>
      );
    case "bowtie":
      return (
        <>
          <path d="M512 838L372 762V914Z M512 838L652 762V914Z" fill="#4A3BE0" />
          <circle cx="512" cy="838" r="42" fill="#8B7BFF" />
        </>
      );
    case "megaphone":
      return (
        <>
          <path d="M604 800L860 620V960L604 880Z" fill="#FFF4E2" />
          <path d="M860 606V974" stroke="#FFC64A" strokeWidth="44" strokeLinecap="round" />
          <rect x="556" y="784" width="76" height="112" rx="26" fill="#FFC64A" />
        </>
      );
    case "visor":
      return (
        <>
          <rect x="200" y="204" width="624" height="84" rx="42" fill="#1F9D68" />
          <path d="M196 288H828C800 372 660 384 512 384C364 384 224 372 196 288Z" fill="#3DDC97" fillOpacity="0.9" />
        </>
      );
    case "hardhat":
      return (
        <>
          <path d="M214 330C214 40 810 40 810 330Z" fill="#FFC64A" />
          <rect x="462" y="80" width="100" height="250" rx="40" fill="#FFE09A" />
          <rect x="150" y="306" width="724" height="62" rx="31" fill="#F2A41F" />
        </>
      );
  }
}
