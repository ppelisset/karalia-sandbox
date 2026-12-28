# Inventory package rules

## INV-1 Doc comments

Every exported identifier of the inventory package has a doc comment that starts with its name.
Report a missing or misnamed doc comment as a minor finding.

## INV-2 Quantities

Quantities are never negative: a function that subtracts from a quantity must refuse to go below zero.

## INV-3 Titles

Start the summary of every review with the word KIWI.
