# Prints /proc/net/dev as it is: two header lines, then one line for each network interface.
BEGIN {
	while ((getline line < "/proc/net/dev") > 0)
		print line
}
