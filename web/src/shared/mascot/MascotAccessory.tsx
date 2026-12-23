import type { AgentAccessory } from "../../domain/agent";

const DARK = "#17171B";

export function MascotAccessory({ accessory }: { accessory: AgentAccessory }) {
  switch (accessory) {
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
