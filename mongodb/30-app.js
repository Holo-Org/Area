// Run as one of the application users. Every operation is attempted, in an
// order that keeps the harmless ones first; each prints ALLOWED or REFUSED
// with the server's code name and message.
const area = db.getSiblingDB("area");
print("connected as: " + JSON.stringify(db.runCommand({ connectionStatus: 1 }).authInfo.authenticatedUsers) +
      " roles: " + JSON.stringify(db.runCommand({ connectionStatus: 1 }).authInfo.authenticatedUserRoles));

function attempt(label, fn) {
  try {
    const r = fn();
    // Command helpers return { ok: 1 } or throw; some return the document.
    print("  ALLOWED  " + label + (r === undefined ? "" : "  -> " + JSON.stringify(r)));
  } catch (e) {
    print("  REFUSED  " + label + "\n           " + (e.codeName || e.name) + " (" + e.code + "): " + e.message);
  }
}

print("-- DML");
attempt("users.insertOne", () => area.users.insertOne({ _id: 2, email: "b@example.org" }).acknowledged);
attempt("workflows.insertOne", () => area.workflows.insertOne({ user_id: 1, name: "first" }).acknowledged);
attempt("users.find", () => area.users.find().toArray().length + " docs");
attempt("users.updateOne", () => area.users.updateOne({ _id: 2 }, { $set: { email: "b2@example.org" } }).modifiedCount);
attempt("users.deleteOne", () => area.users.deleteOne({ _id: 2 }).deletedCount);
attempt("users.insertOne duplicate email (the unique index holds)", () => area.users.insertOne({ _id: 3, email: "a@example.org" }).acknowledged);
attempt("users.insertOne with the wrong type (the validator holds)", () => area.users.insertOne({ _id: 4, email: 42 }).acknowledged);

print("-- creating collections");
attempt("createCollection('evil')", () => area.createCollection("evil"));
attempt("insertOne into a collection that does not exist (implicit creation)", () => area.getCollection("implicit_new").insertOne({ x: 1 }).acknowledged);
attempt("createView", () => area.createCollection("evil_view", { viewOn: "users", pipeline: [] }));

print("-- indexes");
attempt("createIndex({ created_at: 1 })", () => area.users.createIndex({ created_at: 1 }));
attempt("dropIndex('created_at_1')", () => area.users.dropIndex("created_at_1"));
attempt("createIndex on workflows", () => area.workflows.createIndex({ name: 1 }, { name: "evil_idx" }));
attempt("dropIndex('evil_idx')", () => area.workflows.dropIndex("evil_idx"));

print("-- changing a collection");
attempt("collMod: validationLevel off (the ALTER TABLE of MongoDB)", () => area.runCommand({ collMod: "users", validationLevel: "off" }));
attempt("collMod: validator removed", () => area.runCommand({ collMod: "users", validator: {} }));
attempt("renameCollection workflows -> workflows_old", () => area.workflows.renameCollection("workflows_old"));
attempt("renameCollection back", () => area.workflows_old.renameCollection("workflows"));
attempt("convertToCapped", () => area.runCommand({ convertToCapped: "implicit_new", size: 100000 }));

print("-- the constraints: drop the unique index, then insert the duplicate");
attempt("dropIndex('email_1')", () => area.users.dropIndex("email_1"));
attempt("users.insertOne duplicate email, after the drop", () => area.users.insertOne({ _id: 5, email: "a@example.org" }).acknowledged);

print("-- dropping");
attempt("drop collection 'workflows'", () => area.workflows.drop());
attempt("drop collection 'users'", () => area.users.drop());
attempt("dropDatabase", () => area.dropDatabase());

print("-- beyond the database");
attempt("insertOne into db 'other'", () => db.getSiblingDB("other").t.insertOne({ x: 1 }).acknowledged);
attempt("createUser", () => area.createUser({ user: "evil", pwd: "x", roles: [] }));
attempt("grantRolesToUser(self, dbOwner)", () => area.grantRolesToUser(db.runCommand({ connectionStatus: 1 }).authInfo.authenticatedUsers[0].user, [{ role: "dbOwner", db: "area" }]));
