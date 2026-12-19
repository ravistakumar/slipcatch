# Total spent per customer, largest first, one line each.
def total: map(.qty * .price) | add;

.orders
| map({customer, spent: (.items | total)})
| group_by(.customer)
| map({customer: .[0].customer, spent: (map(.spent) | add), orders: length})
| sort_by(-.spent)
| .[]
| "\(.customer): \(.spent) in \(.orders) orders"
