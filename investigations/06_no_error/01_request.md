# All steps are ok

A house has 24 flats. Every three months a program reads the water meters and
writes the bills. You look after it. Mr Demir, the caretaker, writes to you:

> Mrs Kaya in flat 12 has got a bill for water: 310.80 euros, from July to
> September. She lives alone, and for the three months before it was 75.60.
> She has sent me a photo of her meter, number 12. On 30 September it showed
> 21. I have looked into your log. Every step says "ok", and the sum for the
> house is right, too. I would like to write her a new bill by hand, so that
> there is peace. Or can you see what it is?

A cubic metre costs 4.20 euros. Meter 1 is in flat 1, meter 2 in flat 2, and
so on. The program works in steps, and each one leaves a file:

```
0_names.csv       who lives where
1_readings.csv    what the meters showed at the beginning and at the end
2_used.csv        how much went through each meter
3_flats.csv       how much each flat has used
4_bills.csv       what each flat has to pay
steps.log         what the program says about itself
```

They are in `journal/investigations/06_no_error/code/`. Please do not open
them yet. Plan 30 minutes, which is a guess. (The house, the people and the
numbers are invented.)
