// Run without credentials against a mongod started with --auth and no user:
// the localhost exception lets the first connection create the first user,
// and only that. Passwords come from the environment (test values, made up
// by run.sh), never from the file.
const admin = db.getSiblingDB("admin");
admin.createUser({ user: "admin", pwd: process.env.ADMIN_PW, roles: [{ role: "root", db: "admin" }] });
print("created admin (root)");
