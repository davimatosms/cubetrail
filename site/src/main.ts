import "@fontsource-variable/mona-sans/wdth.css";
import { startApprovalDemo } from "./approvalDemo";
import { startFilm } from "./film";
import { startMarquee } from "./marquee";
import { startScrollTrail } from "./scrollTrail";
import { spreadTeamOnScroll } from "./teamSpread";
import { startWalkers } from "./walkers";
import "./styles.css";

const isStill = matchMedia("(prefers-reduced-motion: reduce)").matches;

const hero = document.querySelector<HTMLElement>(".hero");
if (hero) void startWalkers(hero, isStill);
if (hero && !isStill) addEventListener("scroll", () => hero.style.setProperty("--scrolled", `${Math.min(scrollY, hero.offsetHeight)}px`), { passive: true });

startScrollTrail(hero);

const team = document.querySelector<HTMLElement>(".team");
if (team && !isStill) spreadTeamOnScroll(team);

const film = document.querySelector<HTMLElement>(".film-card");
if (film) startFilm(film);

const marquee = document.querySelector<HTMLElement>(".marquee");
if (marquee && !isStill) startMarquee(marquee);

const demo = document.querySelector<HTMLElement>(".demo");
if (demo) startApprovalDemo(demo);

// O navegador baixa o arquivo sem sair da página, então ela mostra o que fazer com ele.
const install = document.querySelector<HTMLElement>("#install");
for (const button of document.querySelectorAll(".button[download]")) {
  button.addEventListener("click", () => install?.scrollIntoView());
}
