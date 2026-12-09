import { useGSAP } from "@gsap/react";
import gsap from "gsap";
import { ScrollTrigger } from "gsap/ScrollTrigger";

// Registered once, as the GSAP React guide does it, and only in the browser:
// registering wakes GSAP's ticker, which sets a timer, and the Worker may not
// set one while a module loads. On the server nothing animates; useGSAP's
// callbacks run in effects, after hydration.
if (typeof window !== "undefined") gsap.registerPlugin(useGSAP, ScrollTrigger);

export { gsap, ScrollTrigger, useGSAP };
