import { useState } from 'react'
import { useRouter } from 'next/router'
import {
  Container,
  Box,
  TextField,
  Button,
  Typography,
  Paper,
  Alert,
  MenuItem,
} from '@mui/material'

export default function NewEnvironment() {
  const router = useRouter()
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const [region, setRegion] = useState('eu-central-1')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const regions = [
    'us-east-1',
    'us-west-2',
    'eu-central-1',
    'eu-west-1',
    'ap-southeast-1',
  ]

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setLoading(true)
    setError('')

    const token = localStorage.getItem('token')
    console.log('📌 Token from localStorage:', token ? 'Exists' : 'MISSING')

    if (!token) {
      setError('You must be logged in')
      router.push('/login')
      return
    }

    try {
      const url = 'http://localhost:8080/api/v1/environments'
      const body = JSON.stringify({ name, description, region })

      console.log('📤 Sending to:', url)
      console.log('📤 With body:', body)
      console.log('📤 With Authorization:', `Bearer ${token.substring(0, 20)}...`)

      const res = await fetch(url, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${token}`,
        },
        body: body,
      })

      const data = await res.json()
      console.log('📥 Response status:', res.status)
      console.log('📥 Response data:', data)

      if (res.ok) {
        router.push('/dashboard')
      } else {
        setError(data.error || 'Failed to create environment')
      }
    } catch (err) {
      console.error('❌ Network error:', err)
      setError('Network error. Is backend running?')
    } finally {
      setLoading(false)
    }
  }

  return (
    <Container maxWidth="sm">
      <Box display="flex" justifyContent="center" alignItems="center" minHeight="100vh">
        <Paper elevation={3} sx={{ p: 4, width: '100%' }}>
          <Typography variant="h4" align="center" gutterBottom>
            Create New Environment
          </Typography>

          {error && (
            <Alert severity="error" sx={{ mb: 2 }}>
              {error}
            </Alert>
          )}

          <form onSubmit={handleSubmit}>
            <TextField
              fullWidth
              label="Environment Name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              margin="normal"
              required
              placeholder="e.g., my-dev-env"
            />

            <TextField
              fullWidth
              label="Description"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              margin="normal"
              multiline
              rows={3}
              placeholder="Describe your environment"
            />

            <TextField
              fullWidth
              select
              label="Region"
              value={region}
              onChange={(e) => setRegion(e.target.value)}
              margin="normal"
              required
            >
              {regions.map((r) => (
                <MenuItem key={r} value={r}>
                  {r}
                </MenuItem>
              ))}
            </TextField>

            <Box display="flex" gap={2} mt={3}>
              <Button
                fullWidth
                variant="outlined"
                onClick={() => router.push('/dashboard')}
              >
                Cancel
              </Button>
              <Button
                fullWidth
                type="submit"
                variant="contained"
                disabled={loading}
              >
                {loading ? 'Creating...' : 'Create Environment'}
              </Button>
            </Box>
          </form>
        </Paper>
      </Box>
    </Container>
  )
}