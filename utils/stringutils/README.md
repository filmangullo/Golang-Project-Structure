# `/utils/stringutils`

### Introduction
Go includes a variety of functions for manipulating string values. 
Many of these functions are used by the Go standard library itself;
however, you are free to use them in your own applications if you find them convenient.


- The **`stringutils.After`** method returns everything after the given value in a string. The entire string will be returned if the value does not exist within the string:
- The **`stringutils.Int8CoalescePositive`** method ensure the minimum value is 1 (or def result) is int8:
- The **`stringutils.Int16CoalescePositive`** method ensure the minimum value is 1 (or def result) is int16:
- The **`stringutils.Int32CoalescePositive`** method ensure the minimum value is 1 (or def result) is int32:
- The **`stringutils.Int64CoalescePositive`** method ensure the minimum value is 1 (or def result) is int64:
- The **`stringutils.IntCoalescePositive`** method ensure the minimum value is 1 (or def result) is int:
- The **`stringutils.IsInteger`** method whether the given value is of an integer type such as int, int8 - int64, uint, etc:
- The **`stringutils.IsSlug`** method determines whether the given string is a valid Slug:
- The **`stringutils.Lower`** method converts the given string to lowercase:
- The **`stringutils.Slug`** method method generates a URL friendly "slug" from the given string:
- The **`stringutils.StringPointer`** method converts the given string into a *string:
- The **`stringutils.ToInt8`** method converts the given string to int8:
- The **`stringutils.Int8ToPointer`** method converts the given int8 to int8 pointer:
- The **`stringutils.ToInt16`** method converts the given string to int16:
- The **`stringutils.Int16ToPointer`** method converts the given int16 to int16 pointer:
- The **`stringutils.ToInt32`** method converts the given string to int32:
- The **`stringutils.Int32ToPointer`** method converts the given int32 to int32 pointer:
- The **`stringutils.ToInt64`** method converts the given string to int64:
- The **`stringutils.Int64ToPointer`** method converts the given int64 to int64 pointer:
- The **`stringutils.ToInt`** method converts the given string to int:
- The **`stringutils.IntToPointer`** method converts the given int to int pointer:
