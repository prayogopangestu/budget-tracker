# Postman Collection - Budget Tracker API

This directory contains a comprehensive Postman collection for testing the Budget Tracker API.

## Files

- [`Budget_Tracker_API.postman_collection.json`](Budget_Tracker_API.postman_collection.json) - Complete API collection with all endpoints

## How to Import

1. Open Postman
2. Click on **Import** in the top left corner
3. Select **Upload Files**
4. Choose `Budget_Tracker_API.postman_collection.json`
5. Click **Import**

## Collection Structure

The collection is organized into the following folders:

### 1. Health Check

- **Health Check** - Verify API is running

### 2. Authentication

- **Register User** - Create a new user account
- **Login** - Authenticate and get JWT tokens (automatically saves tokens)
- **Refresh Token** - Refresh access token using refresh token
- **Logout** - Logout and invalidate tokens

### 3. Users

- **Get Current User** - Get current user profile
- **Update Current User** - Update user profile
- **Delete Current User** - Delete user account
- **Get User by ID (Admin)** - Get user by ID (admin only)

### 4. Categories

- **Get All Categories** - Get all categories for current user
- **Create Category** - Create a new category
- **Get Category by ID** - Get category by ID
- **Update Category** - Update category by ID
- **Delete Category** - Delete category by ID

### 5. Transactions

- **Get All Transactions** - Get all transactions with pagination
- **Create Transaction** - Create a new transaction
- **Get Transaction by ID** - Get transaction by ID
- **Update Transaction** - Update transaction by ID
- **Delete Transaction** - Delete transaction by ID
- **Get Transaction Summary** - Get transaction summary for date range

### 6. Budgets

- **Get All Budgets** - Get all budgets for current user
- **Create Budget** - Create a new budget
- **Get Budget by ID** - Get budget by ID
- **Update Budget** - Update budget by ID
- **Delete Budget** - Delete budget by ID
- **Get Budget Progress** - Get progress for all budgets

### 7. Recurring Transactions

- **Get All Recurring Transactions** - Get all recurring transactions
- **Create Recurring Transaction** - Create a new recurring transaction
- **Get Recurring Transaction by ID** - Get recurring transaction by ID
- **Update Recurring Transaction** - Update recurring transaction by ID
- **Delete Recurring Transaction** - Delete recurring transaction by ID
- **Skip Next Occurrence** - Skip next occurrence of recurring transaction

### 8. Reports

- **Monthly Report** - Get monthly financial report
- **Yearly Report** - Get yearly financial report
- **Category Breakdown** - Get category breakdown for date range
- **Trends** - Get financial trends over a period

## Environment Variables

The collection uses the following variables:

| Variable       | Description       | Default Value           |
| -------------- | ----------------- | ----------------------- |
| `baseUrl`      | API base URL      | `http://localhost:3000` |
| `apiVersion`   | API version       | `v1`                    |
| `accessToken`  | JWT access token  | (auto-set after login)  |
| `refreshToken` | JWT refresh token | (auto-set after login)  |
| `userId`       | Current user ID   | (auto-set after login)  |

## Quick Start Guide

### Step 1: Health Check

1. Open the **Health Check** folder
2. Click on **Health Check** request
3. Click **Send**
4. You should see a 200 OK response

### Step 2: Register User

1. Open the **Authentication** folder
2. Click on **Register User** request
3. Click **Send**
4. You should see a success response with user data

### Step 3: Login

1. Click on **Login** request
2. Click **Send**
3. The collection will automatically save:
   - `accessToken` - Used for authenticated requests
   - `refreshToken` - Used to refresh access token
   - `userId` - Used for user-specific operations

### Step 4: Test Other Endpoints

1. Now you can test any other endpoint
2. All authenticated endpoints will automatically use the `accessToken`

## Example Workflow

### Create a Category and Transaction

1. **Create Category**
   - Go to **Categories** → **Create Category**
   - Send the request with category data
   - Copy the `id` from the response

2. **Create Transaction**
   - Go to **Transactions** → **Create Transaction**
   - Paste the category `id` in the `category_id` field
   - Send the request

3. **Get Transaction Summary**
   - Go to **Transactions** → **Get Transaction Summary**
   - Adjust the date range if needed
   - Send the request to see your spending summary

### Create a Budget

1. **Create Budget**
   - Go to **Budgets** → **Create Budget**
   - Use the same category `id` from before
   - Set your budget amount and period
   - Send the request

2. **Check Budget Progress**
   - Go to **Budgets** → **Get Budget Progress**
   - Send the request to see how much you've spent vs. your budget

## Tips

1. **Variable Replacement**: Use `{{variableName}}` syntax in request bodies and URLs
2. **Auto-save Tokens**: The Login request automatically saves tokens to collection variables
3. **Test Scripts**: Some requests have test scripts that automatically save response data
4. **Environment**: Create a Postman Environment to manage different configurations (dev, staging, prod)

## Common Issues

### "Unauthorized" Error

- Make sure you've logged in first
- Check that the `accessToken` variable is set
- Try refreshing the token if it's expired

### "Category Not Found"

- Make sure you've created a category first
- Check that you're using the correct category ID
- Verify the category belongs to your user account

### "Invalid Date Format"

- Use ISO 8601 format: `YYYY-MM-DD`
- Example: `2024-01-15`

## Advanced Usage

### Create Multiple Users

1. Use different email addresses for registration
2. Login with different users
3. Each user will have their own data (categories, transactions, budgets)

### Test Pagination

1. Create multiple transactions
2. Use the `page` and `limit` query parameters in **Get All Transactions**
3. Navigate through pages

### Test Date Range Queries

1. Create transactions with different dates
2. Use **Transaction Summary** and **Category Breakdown** with different date ranges
3. Analyze your spending patterns

## Next Steps

After testing the API with Postman, you can:

1. **Build a Frontend**: Use this API to build a web or mobile application
2. **Automate Tests**: Create automated tests using Postman's Collection Runner or Newman
3. **Integrate with CI/CD**: Add API tests to your continuous integration pipeline
4. **Monitor Kafka**: Access Kafka UI at `http://localhost:8080` to monitor events

## Additional Resources

- [API Documentation](../README.md)
- [Project Architecture](../plans/architecture-plan.md)
- [Running Guide](../plans/panduan-menjalankan-project.md)

## Support

If you encounter any issues:

1. Check the API logs: `docker-compose logs -f api`
2. Verify all services are running: `docker-compose ps`
3. Check the database connection: `docker-compose exec postgres psql -U budgettracker -d budgettracker`
4. **Integrate with CI/CD**: Add API tests to your continuous integration pipeline
5. **Monitor Kafka**: Access Kafka UI at `http://localhost:8080` to monitor events

## Additional Resources

- [API Documentation](../README.md)
- [Project Architecture](../plans/architecture-plan.md)
- [Running Guide](../plans/panduan-menjalankan-project.md)

## Support

If you encounter any issues:

1. Check the API logs: `docker-compose logs -f api`
2. Verify all services are running: `docker-compose ps`
3. Check the database connection: `docker-compose exec postgres psql -U budgettracker -d budgettracker`
