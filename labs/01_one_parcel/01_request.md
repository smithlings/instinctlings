# One parcel

You look after the program of a small shop that sells tablecloths. Orders come
in on the website, and a parcel firm brings the goods. Ines, who answers the
phone, writes to you:

> Café Sol has just called. They ordered ten cloths twelve days ago and
> nothing has come. In our order book everything is right. I have sent it once
> more, by express, with a label written by hand, for 40 euros. That is the
> third one this quarter! Can you find out whether the parcel firm loses our
> parcels?

This is a lab. There is a small program that sends one order on its way, from
the form on the website to the door of the customer. Open a second terminal in
the folder of the course, and stay in this folder for the rest of the lab:

```
cd journal/labs/01_one_parcel/code
```

Run it with these two orders:

```
go run . "Ana Lima" "Hafenstr. 5" "20457 Hamburg"
go run . "Café Sol" "Hafenstr. 5; back yard" "20457 Hamburg"
```

(The shop, the parcel firm and all people are invented. Plan 20 minutes.)
