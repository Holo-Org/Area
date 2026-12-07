// Run as admin. The roles and users of the scenario.
const area = db.getSiblingDB("area");

// The migration role: built-in dbOwner on `area` only (it can do anything in
// that database and nothing in the others).
area.createUser({ user: "area_owner", pwd: process.env.OWNER_PW, roles: [{ role: "dbOwner", db: "area" }] });

// Variant 1: the built-in role everyone reaches for.
area.createUser({ user: "area_app_rw", pwd: process.env.APP_PW, roles: [{ role: "readWrite", db: "area" }] });

// Variant 2: a custom role with data actions only, on every collection of `area`
// (collection: "" means all of them).
area.createRole({
  role: "area_dml",
  privileges: [{ resource: { db: "area", collection: "" }, actions: ["find", "insert", "update", "remove"] }],
  roles: [],
});
area.createUser({ user: "area_app_dml", pwd: process.env.APP_PW, roles: [{ role: "area_dml", db: "area" }] });

// Variant 3: the same actions, but only on the two collections of the schema.
area.createRole({
  role: "area_dml_scoped",
  privileges: [
    { resource: { db: "area", collection: "users" }, actions: ["find", "insert", "update", "remove"] },
    { resource: { db: "area", collection: "workflows" }, actions: ["find", "insert", "update", "remove"] },
  ],
  roles: [],
});
area.createUser({ user: "area_app_scoped", pwd: process.env.APP_PW, roles: [{ role: "area_dml_scoped", db: "area" }] });

// What the server itself says the built-in role holds (rolesInfo, showPrivileges),
// for the resource that is the whole database.
const rw = area.runCommand({ rolesInfo: { role: "readWrite", db: "area" }, showPrivileges: true, showBuiltinRoles: true }).roles[0];
print("built-in readWrite on area, actions for the whole database (collection \"\"):");
printjson(rw.privileges.filter((p) => p.resource.db === "area" && p.resource.collection === "").flatMap((p) => p.actions).sort());

print("users:");
printjson(area.getUsers().users.map((u) => ({ user: u.user, roles: u.roles })));
print("custom roles:");
printjson(area.getRoles({ showPrivileges: true }).roles.map((r) => ({ role: r.role, privileges: r.privileges })));
