import { expect, test } from "@playwright/test";
import {
	createTestUser,
	loginInBrowser,
	redeemInvite,
	type TestUser,
} from "../fixtures/api-helpers";
import { createGroupApi } from "../fixtures/group-helpers";
import { fetchGroupInviteLink } from "../fixtures/invite-helpers";

function uniqueGroupName(prefix: string): string {
	return `E2E ${prefix} ${Date.now().toString(36)}`;
}

test.describe("group rail context menu", () => {
	test.describe.configure({ mode: "serial" });

	let owner: TestUser;
	let member: TestUser;
	let groupId = "";
	let groupName = "";
	let defaultChannelId = "";

	test.beforeAll(async ({ request }) => {
		owner = await createTestUser(request, "rail_own", "Rail Owner");
		member = await createTestUser(request, "rail_mem", "Rail Member");
		groupName = uniqueGroupName("Rail Menu");
		const created = await createGroupApi(request, owner, groupName);
		groupId = created.id;
		defaultChannelId = created.default_channel_id;
		const link = await fetchGroupInviteLink(request, owner, groupId);
		await redeemInvite(request, member, link.token);
	});

	test("owner sees Invite To Group in rail context menu and opens invite dialog", async ({
		page,
		context,
	}) => {
		await loginInBrowser(context, owner);
		await page.goto(
			`/channel/${encodeURIComponent(groupId)}/${encodeURIComponent(defaultChannelId)}`,
		);

		const groupTile = page.getByRole("button", { name: groupName });
		await expect(groupTile).toBeVisible();
		await groupTile.click({ button: "right" });

		const inviteItem = page.getByRole("menuitem", { name: /invite to group/i });
		await expect(inviteItem).toBeVisible();
		await expect(page.getByRole("menuitem", { name: /leave group/i })).toBeHidden();

		await inviteItem.click();
		await expect(page.getByRole("dialog")).toBeVisible();
	});

	test("member can leave group via rail context menu confirmation and falls back to /discover", async ({
		page,
		context,
	}) => {
		await loginInBrowser(context, member);
		await page.goto(
			`/channel/${encodeURIComponent(groupId)}/${encodeURIComponent(defaultChannelId)}`,
		);

		const groupTile = page.getByRole("button", { name: groupName });
		await expect(groupTile).toBeVisible();
		await groupTile.click({ button: "right" });

		await expect(page.getByRole("menuitem", { name: /invite to group/i })).toBeHidden();
		const leaveItem = page.getByRole("menuitem", { name: /leave group/i });
		await expect(leaveItem).toBeVisible();
		await leaveItem.click();

		const dialog = page.getByRole("dialog", { name: new RegExp(`leave ${groupName}`, "i") });
		await expect(dialog).toBeVisible();

		const leaveResPromise = page.waitForResponse(
			(res) =>
				res.url().includes(`/api/v1/groups/${encodeURIComponent(groupId)}`) &&
				res.request().method() === "DELETE",
		);
		await dialog.getByRole("button", { name: /^leave$/i }).click();

		const leaveRes = await leaveResPromise;
		expect(leaveRes.ok()).toBeTruthy();

		await expect(dialog).toBeHidden();
		await expect(page).toHaveURL(/\/discover(?:\?|$)/, { timeout: 15_000 });
	});
});
