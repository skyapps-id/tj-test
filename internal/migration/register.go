package migration

func RegisterAll(m *Migrator) {
	m.Register(geofencesMigration())
}
