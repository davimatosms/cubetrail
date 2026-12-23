export type AgentColor = "violet" | "blue" | "teal" | "pink";
export type AgentAccessory = "beret" | "headphones" | "glasses" | "hardhat";

export interface Agent {
  id: string;
  name: string;
  role: string;
  color: AgentColor;
  accessory: AgentAccessory;
}
