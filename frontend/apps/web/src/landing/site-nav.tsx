import { useEffect, useState } from "react";
import { REPO_URL } from "#/lib/release";
import { CloseIcon, GithubIcon, MenuIcon } from "#/ui/icons";

const LINKS = [
	{ href: "#demo", label: "Demo" },
	{ href: "#why", label: "Why" },
	{ href: "#how", label: "How" },
	{ href: "#faq", label: "Questions" },
	{ href: "/shop", label: "Shop" },
];

// Sticky three-column navigation: wordmark, section links and GitHub action.
export function SiteNav() {
	const [open, setOpen] = useState(false);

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
							href="#top"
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
							{LINKS.map((link) => (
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
							<a
								href={REPO_URL}
								aria-label="Smoll on GitHub"
								className="inline-flex min-h-11 items-center justify-center gap-2 whitespace-nowrap rounded-full bg-indigo-500 px-3 py-2 text-sm font-medium text-white transition-colors hover:bg-indigo-700"
							>
								<GithubIcon size={16} />
								GitHub
							</a>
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
						{[...LINKS, { href: REPO_URL, label: "GitHub" }].map((link) => (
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
