// Run as area_owner: what is left after an application user's attempts.
const area = db.getSiblingDB("area");
const infos = area.getCollectionInfos({}, { nameOnly: false }).sort((a, b) => (a.name < b.name ? -1 : 1));
if (infos.length === 0) print("  (no collection left)");
for (const info of infos) {
  const o = info.options || {};
  if (info.name.startsWith("system.")) continue; // not readable, even by dbOwner
  if (info.type === "view") {
    print("  " + info.name + ": VIEW on " + o.viewOn);
    continue;
  }
  const c = area.getCollection(info.name);
  print("  " + info.name + ": " + c.countDocuments() + " docs, indexes " +
        JSON.stringify(c.getIndexes().map((i) => i.name + (i.unique ? " (unique)" : ""))) +
        ", validator " + (o.validator && Object.keys(o.validator).length ? "yes" : "none") +
        ", validationLevel " + (o.validationLevel || "strict (default)") +
        (o.capped ? ", CAPPED" : ""));
}
