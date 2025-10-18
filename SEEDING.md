# Database Seeding

This document describes the database seeding functionality for the EddyBits backend.

## Overview

The database seeding system populates your MongoDB database with sample IOT data from JSON files.

## Quick Start

### Prerequisites

1. Ensure MongoDB is running
2. Create a `.env` file with your MongoDB connection string:
   ```
   MONGO_URL=mongodb://localhost:27017
   PORT=8080
   ```

### Running the Seeder

```bash
# Seed IOT data
go run cmd/seed/main.go
```

## JSON Data Integration

The seeder processes the following JSON files from the `dummydata` directory:
- `dummy1.json` - First batch of IOT device data
- `dummy2.json` - Second batch of IOT device data

### JSON Format Expected:
```json
[
  {
    // IOT device data fields
    // The exact schema will be determined by your application's requirements
  }
]
```

## Database Collections

### IOT Data Collection
- Historical IOT device readings
- Data is stored in the `iot_data` collection
- Data is streamed from JSON files for efficient memory usage
- Supports batch processing of large datasets

## Technical Details

### Data Processing Features

- **Batch Processing**: Data is processed in batches of 1000 documents
- **Memory Efficient**: Uses streaming JSON decoder for large files
- **Error Handling**: Graceful error handling with detailed logging
- **Progress Tracking**: Shows number of documents seeded from each file

### Safety Features

- **Streaming Processing**: Handles large JSON files without loading entire file into memory
- **Error Recovery**: Continues processing even if some documents fail
- **Batch Inserts**: Efficient database operations using bulk inserts

## Troubleshooting

### Common Issues

1. **Connection Error**: Check MongoDB is running and `.env` file is correct
2. **JSON File Not Found**: Ensure JSON files are in the `dummydata` directory
3. **Permission Errors**: Check MongoDB user permissions
4. **Invalid JSON**: Verify JSON files are properly formatted arrays

### Data Verification

```bash
# Check data in MongoDB
mongo
> use eddybits
> db.iot_data.countDocuments()
```

## Development

### Adding New Seed Data

1. Add new JSON files to the `dummydata` directory
2. Files should contain an array of IOT data documents
3. Follow the existing JSON schema format

### Custom Seeding

```go
import "github.com/techieEddybit/eddybits_backend/database"

database.SeedDatabase()
```

## Production Considerations

⚠️ **Warning**: This seeding system is designed for development and testing. For production:

1. Use proper data import procedures
2. Implement proper backup and recovery procedures
3. Use environment-specific configurations
4. Consider data validation and sanitization requirements 