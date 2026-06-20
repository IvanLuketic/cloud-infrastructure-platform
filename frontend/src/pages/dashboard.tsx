import { useEffect, useState } from 'react'
import { useRouter } from 'next/router'
import { Container, Box, Typography, Button, Card, CardContent, Grid, CircularProgress } from '@mui/material'
import CloudIcon from '@mui/icons-material/Cloud'

export default function Dashboard() {
  const router = useRouter()
  const [loading, setLoading] = useState(true)
  const [user, setUser] = useState<any>(null)
  const [environments, setEnvironments] = useState([])

  useEffect(() => {
    const token = localStorage.getItem('token')
    if (!token) {
      router.push('/login')
      return
    }

    const userData = localStorage.getItem('user')
    if (userData) setUser(JSON.parse(userData))

    // Fetch environments
    fetch('http://localhost:8080/api/v1/environments', {
      headers: { 'Authorization': `Bearer ${token}` }
    })
      .then(res => res.json())
      .then(data => {
        setEnvironments(data.environments || [])
        setLoading(false)
      })
      .catch(() => setLoading(false))
  }, [router])

  if (loading) {
    return (
      <Box display="flex" justifyContent="center" alignItems="center" minHeight="100vh">
        <CircularProgress />
      </Box>
    )
  }

  return (
    <Container maxWidth="lg">
      <Box py={4}>
        <Box display="flex" justifyContent="space-between" alignItems="center" mb={4}>
          <Box display="flex" alignItems="center" gap={2}>
            <CloudIcon sx={{ fontSize: 40, color: '#1976d2' }} />
            <Typography variant="h4">CloudOps Dashboard</Typography>
          </Box>
          <Button variant="outlined" onClick={() => {
            localStorage.removeItem('token')
            localStorage.removeItem('user')
            router.push('/login')
          }}>
            Logout
          </Button>
        </Box>

        {user && (
          <Typography variant="h6" gutterBottom>
            Welcome, {user.firstName} {user.lastName}!
          </Typography>
        )}

        <Grid container spacing={3} mt={2}>
          <Grid item xs={12} md={4}>
            <Card>
              <CardContent>
                <Typography color="text.secondary">Environments</Typography>
                <Typography variant="h3">{environments.length}</Typography>
              </CardContent>
            </Card>
          </Grid>
          <Grid item xs={12} md={4}>
            <Card>
              <CardContent>
                <Typography color="text.secondary">Status</Typography>
                <Typography variant="h3" color="success.main">● Active</Typography>
              </CardContent>
            </Card>
          </Grid>
          <Grid item xs={12} md={4}>
            <Card>
              <CardContent>
                <Typography color="text.secondary">API</Typography>
                <Typography variant="h3" color="success.main">Connected</Typography>
              </CardContent>
            </Card>
          </Grid>
        </Grid>

        <Box mt={4}>
          <Button variant="contained" onClick={() => router.push('/environments/new')}>
            Create New Environment
          </Button>
        </Box>
      </Box>
    </Container>
  )
}