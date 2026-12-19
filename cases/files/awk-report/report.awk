# Sum sales per region from a CSV with a header line: region,item,units,price
NR == 1 { next }
$3 == "" { bad++; next }
{
    total[$1] += $3 * $4
    units[$1] += $3
    if (!($1 in first)) { first[$1] = NR; order[++n] = $1 }
}
END {
    for (i = 1; i <= n; i++) {
        r = order[i]
        printf("%-6s %5d units %9.2f\n", r, units[r], total[r])
    }
    if (bad) printf("skipped %d short lines\n", bad)
}
