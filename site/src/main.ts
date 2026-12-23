import "@fontsource-variable/inter";
import { addCopyButton } from "./copyButton";
import "./styles.css";

document.querySelectorAll<HTMLElement>(".commands").forEach(addCopyButton);
