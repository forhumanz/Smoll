import { createFileRoute } from "@tanstack/react-router";
import { useState } from "react";
import { SiteNav } from "#/landing/site-nav";

export const Route = createFileRoute("/clothes")({
	component: Clothes,
});

// Static demo: the balance never changes and nothing can be bought.
// Prices and challenge progress are placeholders for the demo.
const BALANCE = 120;

const ITEMS = [
	{
		id: "flamingo-float",
		name: "Flamingo float",
		price: 40,
		color: "bg-peach",
		image: "/shop/flamingo-float.png",
	},
	{
		id: "cowboy-hat",
		name: "Cowboy hat",
		price: 60,
		color: "bg-pink-50",
		image: "/shop/cowboy-hat.png",
	},
	{
		id: "denim-set",
		name: "Denim set",
		price: 30,
		color: "bg-teal-50",
		image: "/shop/denim-set.png",
	},
	{
		id: "hoodie",
		name: "Hoodie",
		price: 80,
		color: "bg-blue-50",
		image: "/shop/hoodie.png",
	},
	{
		id: "sunglasses",
		name: "Sunglasses",
		price: 50,
		color: "bg-indigo-50",
		image: "/shop/sunglasses.png",
	},
	{
		id: "beach-outfit",
		name: "Beach outfit",
		price: 70,
		color: "bg-peach",
		image: "/shop/beach-outfit.png",
	},
];

const CHALLENGES = [
	{
		id: "first-step",
		title: "First step",
		description: "Complete your first good action.",
		progress: 1,
		goal: 1,
		rewardId: "cowboy-hat",
	},
	{
		id: "five-moves",
		title: "Five moves",
		description: "Complete 5 good actions.",
		progress: 2,
		goal: 5,
		rewardId: "sunglasses",
	},
	{
		id: "outdoor-day",
		title: "Outdoor day",
		description: "Complete 3 good actions outside.",
		progress: 1,
		goal: 3,
		rewardId: "beach-outfit",
	},
];

const TABS = [
	{ id: "shop", label: "Shop" },
	{ id: "catalogue", label: "Catalogue" },
	{ id: "challenges", label: "Challenges" },
] as const;

type TabId = (typeof TABS)[number]["id"];

function Clothes() {
	const [tab, setTab] = useState<TabId>("shop");

	return (
		<div className="flex min-h-dvh flex-col">
			<SiteNav
				base="/"
				action={
					<span className="inline-flex min-h-11 items-center gap-2 whitespace-nowrap rounded-full bg-indigo-50 px-3 py-2 text-sm font-medium text-heading">
						{BALANCE}{" "}
						<img src="/berries.png" alt="berries" className="h-5 w-auto" />
					</span>
				}
			/>

			<main className="shell pt-8 pb-section">
				<h1 className="text-title text-balance text-heading">Clothes</h1>

				<div
					role="tablist"
					aria-label="Clothes sections"
					className="mt-8 flex gap-2 rounded-full bg-indigo-100/70 p-1 sm:inline-flex"
				>
					{TABS.map((item) => {
						const selected = tab === item.id;
						return (
							<button
								key={item.id}
								type="button"
								role="tab"
								id={`tab-${item.id}`}
								aria-selected={selected}
								aria-controls={`panel-${item.id}`}
								onClick={() => setTab(item.id)}
								className={`min-h-11 flex-1 rounded-full px-5 text-sm font-medium transition-colors sm:flex-none ${
									selected
										? "bg-white text-heading shadow-soft"
										: "text-paragraph hover:text-heading"
								}`}
							>
								{item.label}
							</button>
						);
					})}
				</div>

				<div
					role="tabpanel"
					id={`panel-${tab}`}
					aria-labelledby={`tab-${tab}`}
					className="mt-10"
				>
					{tab === "shop" && <ShopPanel />}
					{tab === "catalogue" && <CataloguePanel />}
					{tab === "challenges" && <ChallengesPanel />}
				</div>
			</main>
		</div>
	);
}

function ShopPanel() {
	return (
		<ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 lg:gap-6">
			{ITEMS.map((item) => (
				<li key={item.id}>
					<article
						className={`flex flex-col gap-5 rounded-4xl p-6 sm:p-8 ${item.color}`}
					>
						<ItemImage item={item} />
						<div className="flex items-center justify-between gap-4">
							<h2 className="text-subtitle text-heading">{item.name}</h2>
							<PriceTag price={item.price} />
						</div>
						<button
							type="button"
							disabled
							className="btn btn-primary w-full disabled:cursor-not-allowed disabled:opacity-60"
						>
							Buy
						</button>
					</article>
				</li>
			))}
		</ul>
	);
}

function CataloguePanel() {
	return (
		<ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 lg:gap-6">
			{ITEMS.map((item) => (
				<li key={item.id}>
					<article
						className={`flex flex-col gap-5 rounded-4xl p-6 sm:p-8 ${item.color}`}
					>
						<ItemImage item={item} />
						<div className="flex items-center justify-between gap-4">
							<h2 className="text-subtitle text-heading">{item.name}</h2>
							<PriceTag price={item.price} />
						</div>
						<p className="text-sm text-caption">Not owned yet</p>
					</article>
				</li>
			))}
		</ul>
	);
}

function ChallengesPanel() {
	return (
		<ul className="grid gap-4 lg:grid-cols-3 lg:gap-6">
			{CHALLENGES.map((challenge) => {
				const reward = ITEMS.find((item) => item.id === challenge.rewardId);
				const done = challenge.progress >= challenge.goal;
				return (
					<li key={challenge.id}>
						<article className="flex flex-col gap-5 rounded-4xl bg-cream-deep p-6 sm:p-8">
							<div className="flex flex-col gap-2">
								<h2 className="text-subtitle text-heading">
									{challenge.title}
								</h2>
								<p className="text-pretty">{challenge.description}</p>
							</div>
							<p className="text-sm font-medium text-heading tabular-nums">
								{challenge.progress} / {challenge.goal}
							</p>
							{reward && (
								<div className="flex items-center gap-4 rounded-3xl bg-white p-4">
									<img
										src={reward.image}
										alt=""
										className="size-16 rounded-2xl object-contain"
									/>
									<p className="text-sm text-paragraph">
										Reward:{" "}
										<span className="font-medium text-heading">
											{reward.name}
										</span>
										{done ? " (unlocked)" : ""}
									</p>
								</div>
							)}
						</article>
					</li>
				);
			})}
		</ul>
	);
}

function ItemImage({ item }: { item: (typeof ITEMS)[number] }) {
	return (
		<div className="flex h-56 items-center justify-center overflow-hidden rounded-3xl bg-white/60">
			<img
				src={item.image}
				alt={item.name}
				className="size-full object-contain"
			/>
		</div>
	);
}

function PriceTag({ price }: { price: number }) {
	return (
		<p className="inline-flex items-center gap-1.5 text-sm font-medium text-indigo-700">
			{price} <img src="/berries.png" alt="berries" className="h-4 w-auto" />
		</p>
	);
}
