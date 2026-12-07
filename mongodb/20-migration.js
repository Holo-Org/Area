// Run as area_owner. The migration: the collections, their unique indexes
// (MongoDB's constraints) and a JSON Schema validator (its column types).
// Idempotent: run.sh runs it again before each variant to reset the data.
const area = db.getSiblingDB("area");
area.dropDatabase(); // the reset; the users live in `admin`, so they stay

area.createCollection("users", {
  validator: { $jsonSchema: { bsonType: "object", required: ["email"], properties: { email: { bsonType: "string" } } } },
});
area.users.createIndex({ email: 1 }, { unique: true });

area.createCollection("workflows");
area.workflows.createIndex({ user_id: 1, name: 1 }, { unique: true });

area.users.insertOne({ _id: 1, email: "a@example.org" });
print("collections: " + JSON.stringify(area.getCollectionNames()));
print("users indexes: " + JSON.stringify(area.users.getIndexes().map((i) => i.name + (i.unique ? " (unique)" : ""))));
