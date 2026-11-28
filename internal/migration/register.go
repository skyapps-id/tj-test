package migration

func RegisterAll(m *Migrator) {
	m.Register(geofencesMigration())
	m.Register(vehicleLocationsMigration())
	m.Register(vehicleGeofenceStatesMigration())
}
