# Dispatch Management Service

## Quick Start

### Setting up the Environment
To start off, copy the `sample.env` file:
```bash
cd api
cp sample.env .env
```

And update the values based on your current setup.

### Running the Service

To run the application locally, use the following command:
```bash
cd api
go run ./delivery/main.go
```

To build the project, use the following command:
```bash
go build -o ./path/filename ./delivery
```

The build can then be executed using:
```bash
./path/filename 
```

### Development
In the `api/` directory, config for [fresh](https://github.com/zzwx/fresh) can be found. This package allows the application to re-build and re-launch whenever changes to the tracked files are made. To use fresh, download the package on your local machine and execute the `fresh` command in the root of the project.
```bash
go install github.com/zzwx/fresh@latest
```

In the root of the project:
```bash
fresh
```
