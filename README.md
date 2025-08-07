# Parquet File Builder

This is a tool to build Parquet files based on a YAML schema definition.

## Description

This project provides a command-line tool written in Go to generate Parquet files. You can define the data schema in a `schema.yaml` file, and the tool will generate a Parquet file with dummy data according to that schema.

## Features

- Generate Parquet files from a YAML schema.
- Customizable schema definition.
- Simple command-line interface.

## Usage

1.  **Define your schema:**
    Create or modify the `schema.yaml` file to define the structure of your Parquet file.

    Example `schema.yaml`:
    ```yaml
    name: User
    fields:
      - name: id
        type: INT64
      - name: name
        type: UTF8
      - name: email
        type: UTF8
      - name: age
        type: INT32
      - name: created_at
        type: TIMESTAMP_MILLIS
    ```

2.  **Build the project (if necessary):**
    ```bash
    go build
    ```

3.  **Run the tool:**
    ```bash
    ./parquet-file-builder
    ```
    This will generate a Parquet file (e.g., `user.parquet`) in the project root.

## Schema

The schema is defined in `schema.yaml` with the following structure:

-   `name`: The name of the schema.
-   `fields`: A list of fields, each with:
    -   `name`: The name of the field.
    -   `type`: The data type of the field (e.g., `INT64`, `UTF8`, `TIMESTAMP_MILLIS`).

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
