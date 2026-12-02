import { expect, test } from "@playwright/test";
import { createTestUser, loginInBrowser, type TestUser } from "../fixtures/api-helpers";
import { createGroupApi } from "../fixtures/group-helpers";

test.describe("sidebar view mode (Compact vs Full)", () => {
	test.describe.configure({ mode: "serial" });

	let owner: TestUser;
	let groupId = "";
	let defaultChannelId = "";

	test.beforeAll(async ({ request }) => {
		owner = await createTestUser(request, "sv_own", "Sidebar View Owner");
		const created = await createGroupApi(
			request,
			owner,
			`E2E SidebarView ${Date.now().toString(36)}`,
		);
		groupId = created.id;
		defaultChannelId = created.default_channel_id;
	});

	test("mobile defaults to Full mode while desktop defaults to Compact", async ({
		page,
		context,
	}) => {
		await loginInBrowser(context, owner);
		await page.setViewportSize({ width: 390, height: 844 });
		await page.goto(
			`/channel/${encodeURIComponent(groupId)}/${encodeURIComponent(defaultChannelId)}`,
		);

		// Mobile (< md) defaults to Recent flat list + Full mode 2-line preview
		await expect(page.getByText("Recent", { exact: true })).toBeVisible();
		await expect(page.getByText("No messages yet").first()).toBeVisible();

		// Tap Sections card -> switches to categorized view, then back to Recent
		await page.getByRole("button", { name: "Sections" }).click();
		await expect(page.getByText("Recent", { exact: true })).toBeHidden();
		await page.getByRole("button", { name: "Recent" }).click();
		await expect(page.getByText("Recent", { exact: true })).toBeVisible();

		// Desktop (>= md) Auto mode resolves to Compact: 2-line preview subtext disappears
		await page.setViewportSize({ width: 1280, height: 800 });
		await expect(page.getByText("No messages yet")).toBeHidden();
	});

	test("switching to Full mode in Appearance shows You: prefix after sending message", async ({
		page,
		context,
	}) => {
		await loginInBrowser(context, owner);
		await page.setViewportSize({ width: 1280, height: 800 });
		await page.goto(
			`/channel/${encodeURIComponent(groupId)}/${encodeURIComponent(defaultChannelId)}`,
		);

		// Open User Settings -> Appearance -> select Full
		await page
			.getByRole("button", { name: /settings/i })
			.first()
			.click();
		await page.getByRole("button", { name: /appearance/i }).click();
		await page.getByTestId("sidebar-view-mode-full").click();
		await page.keyboard.press("Escape");

		await expect(page.getByText("No messages yet").first()).toBeVisible();

		// Send a message in the active channel and verify "You:" preview updates
		const msgText = `Hello Full Mode ${Date.now()}`;
		const composer = page.getByRole("textbox").first();
		await composer.fill(msgText);
		await composer.press("Enter");

		await expect(page.getByText("You:").first()).toBeVisible();
		await expect(page.getByText(msgText).first()).toBeVisible();
	});
});
