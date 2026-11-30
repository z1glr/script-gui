#let data = json("data.json")

#table(
  columns: 1,

  data.description.name,
  data.description.description,
  data.datetime,
)

#show table.cell.where(y: 0): set text(weight: "bold")

= Inputs
#for group in data.description.groups [
  == #group.name

  #table(
    columns: (1fr, auto, auto),
    align: (left, right, left),

    table.header("Name", "Value", "Unit"),

    ..group.inputs.map(ii => (ii.label, str(data.inputs.at(ii.id)), ii.at("unit", default: "-"))).flatten(),
  )
]

= Result
#table(
  columns: (1fr, auto, auto),
  align: (left, right, left),

  table.header("Name", "Value", "Unit"),

  ..data.result.results.map(rr => (rr.label, str(rr.value), rr.at("unit", default: "-"))).flatten(),
)
