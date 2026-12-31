const fields = [
  ["area", "Geography"],
  ["year", "Target year"],
  ["pct", "Share (%)"],
  ["operator", "Threshold"],
  ["category", "Eligible technologies"],
  ["denominator", "Share of"],
];
const values = (o, k) => (k === "area" ? "Chile" : o[k]);
for (const side of ["a", "b"]) {
  const form = cell("section", "", "box");
  form.innerHTML =
    "<h3>" +
    (side === "a" ? "Original target" : "Later target") +
    '</h3><select aria-label="Choose ' +
    (side === "a" ? "first" : "second") +
    ' target" id="' +
    side +
    '"></select><div class="ref" id="' +
    side +
    'ref"></div><div class="fields"></div>';
  $("forms").append(form);
  choices(side, [
    ...evidence.map((e, i) => [
      i,
      e.sourceYear +
        " · " +
        e.year +
        " · " +
        e.operator +
        e.pct +
        "% " +
        (e.id === "fuel50" ? "fuels" : "electricity"),
    ]),
    ["own", "Custom target"],
  ]);
  for (const [key, label] of fields) {
    const l = cell(
      "label",
      label,
      ["category", "denominator"].includes(key) ? "line" : "",
    );
    const input = document.createElement(
      key === "operator" ? "select" : "input",
    );
    input.id = side + key;
    input.required = true;
    if (key === "year" || key === "pct") {
      input.type = "number";
      input.min = key === "year" ? 1900 : 0;
      input.max = key === "year" ? 2200 : 100;
      input.step = key === "year" ? 1 : "any";
    }
    l.append(input);
    form.querySelector(".fields").append(l);
    if (key === "operator")
      choices(input.id, [
        ["≥", "≥ At least"],
        [">", "> More than"],
        ["=", "= Stated share"],
      ]);
    input.oninput = () => {
      $(side).value = "own";
      ref(side);
      update();
    };
  }
  $(side).onchange = () => {
    if (val(side) !== "own") fill(side, +val(side));
    else ref(side);
    update();
  };
}
function ref(side) {
  const area = $(side + "ref");
  area.replaceChildren();
  if (val(side) === "own") {
    area.append("Custom entry. Check the definitions against your own source.");
    return;
  }
  const e = evidence[+val(side)];
  const a = cell("a", e.sourceYear + " · " + e.locator);
  a.href = e.url;
  a.target = "_blank";
  a.rel = "noopener";
  area.append(cell("p", e.en), a);
}
function fill(side, i) {
  $(side).value = String(i);
  const e = evidence[i];
  for (const [key] of fields) $(side + key).value = values(e, key);
  ref(side);
}
function update() {
  const invalid = [...document.querySelectorAll("#forms input")].some(
    (x) => !x.validity.valid || !x.value.trim(),
  );
  const differing = [];
  $("checks").replaceChildren();
  for (const [key, label] of fields) {
    if (key === "pct") continue;
    const match =
      val("a" + key)
        .trim()
        .toLowerCase() ===
      val("b" + key)
        .trim()
        .toLowerCase();
    if (!match) differing.push(label.toLowerCase());
    $("checks").append(
      cell(
        "span",
        label + (match ? " · same" : " · differs"),
        match ? "note" : "warn",
      ),
    );
  }
  const diff = Number(val("bpct")) - Number(val("apct"));
  const same = val("a") === val("b") && val("a") !== "own";
  const off = invalid || same || differing.length > 0;
  $("answer").classList.toggle("off", off);
  show(
    "decision",
    invalid
      ? "Check the inputs"
      : same
        ? "Choose two different records"
        : off
          ? "Hold the comparison"
          : (diff > 0 ? "+" : "") +
            Number(diff.toFixed(4)) +
            " percentage points",
  );
  show(
    "summary",
    invalid
      ? "Use a whole target year between 1900 and 2200, a percentage from 0 to 100 and complete all definitions."
      : same
        ? "The two entries are identical."
        : off
          ? "Check the " +
            differing.join(" and ") +
            ". Subtraction could misrepresent the change. When editing, use identical labels only for equivalent definitions."
          : "These fields align. This is the difference between stated targets, not an observed change in generation. Verify source independence before citing it.",
  );
  $("report").disabled = invalid;
}
$("reset").onclick = () => {
  fill("a", 0);
  fill("b", 1);
  update();
};
$("reset").click();
$("report").onclick = () =>
  save(
    "target-review.txt",
    [
      "Target Check",
      ...["a", "b"].map((side) =>
        [
          val(side) === "own" ? "Custom" : evidence[+val(side)].url,
          ...fields.map(([k, l]) => l + " " + val(side + k)),
        ].join("\n"),
      ),
      $("decision").textContent,
      $("summary").textContent,
    ].join("\n\n"),
  );
const reviews = {};
choices(
  "case",
  audit.map((q, i) => [i, i + 1 + " · " + q.tag + " · " + q.prompt]),
);
function inspect() {
  const q = audit[+val("case")],
    e = evidence.find((e) => e.id === q.sourceId);
  show("source", q.context);
  show("claim", q.prompt);
  $("link").href = e.url;
  show("link", e.sourceYear + " · " + e.locator);
  $("score").hidden = !reviews[q.id];
  if (reviews[q.id])
    show(
      "score",
      "Your call: " +
        reviews[q.id] +
        "   ·   Draft reference: " +
        q.reference +
        "\nShort prompt: " +
        q.baseline +
        "   ·   Detailed prompt: " +
        q.candidate +
        "\n" +
        e.en,
    );
}
$("case").onchange = inspect;
$("miss").onclick = () => {
  let i = +val("case");
  do {
    i = (i + 1) % audit.length;
  } while (
    audit[i].candidate !== "Supported" ||
    audit[i].reference !== "Review"
  );
  $("case").value = i;
  inspect();
};
for (const key of ["yes", "no"])
  $(key).onclick = () => {
    reviews[audit[+val("case")].id] = key === "yes" ? "Supported" : "Review";
    inspect();
  };
$("export").onclick = () =>
  save(
    "target-review.jsonl",
    audit
      .map((q) => JSON.stringify({ ...q, human: reviews[q.id] || null }))
      .join("\n") + "\n",
  );
inspect();
