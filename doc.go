// Package doudian provides a concurrent Go client for the DouDian Open Platform.
//
// Use [NewClient] once per application. Business methods accept a context, a shop
// access token and a typed parameter pointer. For example, client.Order.SearchList
// accepts *order.SearchListParams from the services/order package. Use [Ptr] to
// send explicit zero values for optional fields.
//
// Use client.Auth to acquire or refresh shop credentials, client.Webhook for
// event notifications and client.SPI for signed service-provider requests.
package doudian
