// Control-plane components for chunks.cloud. A Minecraft PaaS provider.
// Copyright (C) 2027  Yannic Bastian Rieger
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package postgres_test

import (
	"testing"

	"github.com/spacechunks/control-plane/internal/service/server/postgres"
	"github.com/spacechunks/control-plane/internal/service/server/postgres/migrations"
	testdb "github.com/spacechunks/control-plane/internal/test/db"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	testdb.Run()
	m.Run()
	testdb.Run()
}

func runDB(t *testing.T) *postgres.DB {
	conn := testdb.New(t)
	err := migrations.Migrate(conn.Config().ConnString())
	require.NoError(t, err)
	return postgres.NewDB(nil, conn)
}
