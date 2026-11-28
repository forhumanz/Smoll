import { createFileRoute } from "@tanstack/react-router";
import { DemoSection } from "#/landing/demo-section";
import { Faq } from "#/landing/faq";
import { Hero } from "#/landing/hero";
import { HowItWorks } from "#/landing/how-it-works";
import { SiteNav } from "#/landing/site-nav";
import { Why } from "#/landing/why";

export const Route = createFileRoute("/")({
	component: Home,
});

// The landing page. Sections read top to bottom. The hero sells; the phone demo below it shows the product.
function Home() {
	return (
		<div id="top" className="flex min-h-dvh flex-col">
			<a
				href="#demo"
				className="btn btn-primary sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-50"
			>
				Skip to demo
			</a>
			<SiteNav />
			<main>
				<Hero />
				<Why />
				<DemoSection />
				<HowItWorks />
				<Faq />
			</main>
		</div>
	);
}
