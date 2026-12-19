#!/usr/bin/perl
# Summarise a log of "LEVEL message" lines. Checked with perl -c; main runs only as a script.
use strict;
use warnings;

my %weight = (ERROR => 3, WARN => 2, INFO => 1);

sub parse_line {
    my ($line) = @_;
    my ($level, $msg) = $line =~ /^(\w+)\s+(.*)$/ or return;
    return { level => uc($level), msg => $msg };
}

sub summarise {
    my (@entries) = @_;
    my %count;
    $count{ $_->{level} }++ for @entries;
    return join(', ', map { "$_=$count{$_}" } sort { $weight{$b} <=> $weight{$a} } keys %count);
}

sub main {
    my @lines = ('INFO started', 'WARN slow disk', 'ERROR lost connection', 'INFO stopped');
    print summarise(grep { defined } map { parse_line($_) } @lines), "\n";
}

main() unless caller;
