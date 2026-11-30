# Query an indexed spatial column

Install PostGIS in the database image and enable the extension in a reviewed migration. Select SRID and geometry or geography units explicitly. Use GiST indexes and parameterized sqlc queries scoped to a workspace. Register pgx-geom only when passing typed geometry values.

## Lockset dependencies

```sh
go get github.com/twpayne/go-geom@v1.7.0
go get github.com/twpayne/pgx-geom@v1.0.0
```

## Verification

Check axis order and distances against known coordinates. Verify workspace isolation and inspect EXPLAIN for the spatial index. Run `gobatt check`.
