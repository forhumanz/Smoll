export const SITE_ORIGIN = "http://localhost:3000";

export const SOCIAL_TITLE = "Smoll. Get up right on time.";

// Browser chrome color. Matches the `cream` token in styles.css.
export const THEME_COLOR = "#fffcf5";

export const SOCIAL_DESCRIPTION =
	"Smoll notices inactivity and suggests a short break that fits the moment. An open-source companion to break up sitting, not a doctor.";

export function socialMeta(origin: string) {
	const base = origin.replace(/\/$/, "");
	const image = `${base}/og.png`;
	return [
		{ name: "description", content: SOCIAL_DESCRIPTION },
		{ property: "og:type", content: "website" },
		{ property: "og:site_name", content: "Smoll" },
		{ property: "og:title", content: SOCIAL_TITLE },
		{ property: "og:description", content: SOCIAL_DESCRIPTION },
		{ property: "og:url", content: `${base}/` },
		{ property: "og:image", content: image },
		{ property: "og:image:width", content: "1200" },
		{ property: "og:image:height", content: "630" },
		{
			property: "og:image:alt",
			content:
				"Smoll page: the headline Get up right on time, next to the mascot",
		},
		{ name: "twitter:card", content: "summary_large_image" },
		{ name: "twitter:title", content: SOCIAL_TITLE },
		{ name: "twitter:description", content: SOCIAL_DESCRIPTION },
		{ name: "twitter:image", content: image },
	];
}

// schema.org description of the page, for search engines.
export function structuredData(origin: string) {
	const base = origin.replace(/\/$/, "");
	return {
		"@context": "https://schema.org",
		"@type": "WebApplication",
		name: "Smoll",
		url: `${base}/`,
		description: SOCIAL_DESCRIPTION,
		applicationCategory: "LifestyleApplication",
		operatingSystem: "Any",
		isAccessibleForFree: true,
		license: "https://www.gnu.org/licenses/agpl-3.0.html",
		image: `${base}/og.png`,
		offers: { "@type": "Offer", price: "0", priceCurrency: "EUR" },
	};
}
