# One of them cannot be repaired there

Both are "ended" in your table, and both have paid.

For Mrs Baumann, a message came a second time, because the payment company had
got no answer to the first one. A program that knows which messages it has
already seen would leave it out.

For Mr Okafor there is nothing to leave out. His payment is not in the log.
Between 8 and 12 August nothing arrived. The payment company tries again for
three days, so until 12 August, 06:00. Your server was back at noon. You can
change the program that receives messages as you like: it never received this
one.

Other services have the same limits. Two large ones that send such messages
write it down:

- Stripe "doesn't guarantee the delivery of events in the order that they're
  generated", and tries again for up to three days.
  [Stripe](https://docs.stripe.com/webhooks)
- Shopify says that an app "shouldn't rely on receiving data" from such
  messages. It should fetch the data from time to time and compare.
  [Shopify](https://shopify.dev/docs/apps/build/webhooks/best-practices)

You can find this without knowing them. Take **one** wrong case and go back,
step by step, until you find the place where it was still right. For Mrs
Baumann that place is in your log. For Mr Okafor it is at the payment company.
Six calls with the same complaint need not have the same reason.
