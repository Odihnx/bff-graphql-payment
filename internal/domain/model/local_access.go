package model

import "time"

// Apertura sin conexión (contrato K3 de concepts-apertura-local, vouchers del flujo de pago).

// LockerConnectivity: si el rack está sin conexión y si se le puede pedir un voucher.
type LockerConnectivity struct {
	Online                  bool
	LastSeenAt              *time.Time
	OfflineVoucherAvailable bool
}

// OfflineVoucher: la URL se abre como navegación (nunca con fetch) estando en la red del evento o en
// el Wi-Fi del rack. La arma el emisor (10.43.<n>.1 o 10.42.0.1): el BFF no la toca.
type OfflineVoucher struct {
	URL string
	// WifiSSID: red propia del equipo (desde K3 v1.5, respaldo de la del evento).
	WifiSSID string
	// WifiPassword: clave del Wi-Fi del rack (K3 v1.2); nil si el emisor no la tiene verificada
	// (el usuario usa el sticker). Nunca va a los logs.
	WifiPassword *string
	ValidUntil   time.Time
	// EventNetworkSSID / EventNetworkPassword: red de teléfonos del router del evento (K3 v1.5); nil
	// si el equipo no informó un router registrado (el usuario usa el sticker del router). La clave
	// nunca va a los logs.
	EventNetworkSSID     *string
	EventNetworkPassword *string
	// DeviceNetworkMode: router-cable · router-wifi · ap (K3 v1.5); nil si el equipo nunca informó.
	DeviceNetworkMode *string
}
