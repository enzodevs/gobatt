# Export a workspace spreadsheet

Use a streaming writer for large sheets. Write user input as cell values and create formulas only from trusted application code. Close the workbook and handle flush and close errors before returning the response.

## Lockset dependencies

```sh
go get github.com/xuri/excelize/v2@v2.11.1
```

## Verification

Round-trip a workbook containing a value beginning with an equals sign and check its cell type. Run `gobatt check`.
