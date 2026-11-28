import { type ReactNode, useEffect, useState } from "react";
import { CloseIcon, MenuIcon } from "#/ui/icons";

const LINKS = [
	{ href: "#demo", label: "Demo" },
	{ href: "#why", label: "Why" },
	{ href: "#how", label: "How" },
	{ href: "#faq", label: "Questions" },
];

const SHOP_LINK = { href: "/goodies", label: "Goodies" };

type SiteNavProps = {
	// Prefix for the section links: "" on the landing page, "/" on other pages.
	base?: string;
	// Right-hand action. Defaults to the shop link.
	action?: ReactNode;
};

// Sticky three-column navigation: wordmark, section links and a right-hand action.
export function SiteNav({ base = "", action }: SiteNavProps) {
	const [open, setOpen] = useState(false);
	const sectionLinks = LINKS.map((link) => ({
		...link,
		href: `${base}${link.href}`,
	}));

	useEffect(() => {
		if (!open) return;
		const onKey = (e: KeyboardEvent) => e.key === "Escape" && setOpen(false);
		window.addEventListener("keydown", onKey);
		return () => window.removeEventListener("keydown", onKey);
	}, [open]);

	return (
		<header className="sticky top-0 z-40 pt-[max(0.75rem,env(safe-area-inset-top))] pb-3">
			<div className="shell">
				<div className="flex items-center justify-between gap-x-4 rounded-nav bg-white/85 py-2.5 pr-2.5 pl-5 shadow-soft backdrop-blur-md lg:grid lg:grid-cols-[1fr_auto_1fr] lg:justify-stretch lg:gap-x-12">
					<div className="flex items-center gap-x-10">
						<a
							href={`${base}#top`}
							title="Home"
							aria-label="Smoll, back to top"
							className="text-[26px] leading-none font-bold tracking-tight text-heading"
						>
							Smoll
						</a>
						<span
							className="hidden h-4 w-px bg-line lg:block"
							aria-hidden="true"
						/>
					</div>

					<nav aria-label="Main" className="hidden lg:block">
						<ul className="flex items-center">
							{sectionLinks.map((link) => (
								<li key={link.href}>
									<a
										href={link.href}
										className="inline-flex px-5 py-2.5 text-xl font-medium text-heading transition-colors hover:text-indigo-500"
									>
										{link.label}
									</a>
								</li>
							))}
						</ul>
					</nav>

					<div className="flex items-center justify-self-end gap-x-10">
						<span
							className="hidden h-4 w-px bg-line lg:block"
							aria-hidden="true"
						/>
						<div className="flex items-center gap-x-3 lg:gap-x-2">
							{action ?? (
								<a
									href={SHOP_LINK.href}
									className="inline-flex min-h-11 items-center justify-center gap-2 whitespace-nowrap rounded-full bg-indigo-500 px-3 py-2 text-sm font-medium text-white transition-colors hover:bg-indigo-700"
								>
									{SHOP_LINK.label}
								</a>
							)}
							<button
								type="button"
								aria-expanded={open}
								aria-controls="nav-menu"
								aria-label={open ? "Close menu" : "Open menu"}
								onClick={() => setOpen((value) => !value)}
								className="inline-flex size-11 items-center justify-center rounded-full text-caption transition-colors hover:text-heading lg:hidden"
							>
								{open ? <CloseIcon /> : <MenuIcon />}
							</button>
						</div>
					</div>
				</div>

				{open && (
					<ul
						id="nav-menu"
						className="animate-fade-up mt-2 flex flex-col rounded-nav bg-white p-2 shadow-lift lg:hidden"
					>
						{[...sectionLinks, SHOP_LINK].map((link) => (
							<li key={link.href}>
								<a
									href={link.href}
									onClick={() => setOpen(false)}
									className="btn btn-ghost w-full justify-start"
								>
									{link.label}
								</a>
							</li>
						))}
					</ul>
				)}
			</div>
		</header>
	);
}
