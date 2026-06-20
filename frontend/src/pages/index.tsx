import { useEffect } from 'react'
import { useRouter } from 'next/router'
import { Container, Box, Typography, Button, CircularProgress } from '@mui/material'
import CloudIcon from '@mui/icons-material/Cloud'

export default function Home() {
  const router = useRouter()
  const [loading, setLoading] = useState(true)
  const [isAuthenticated, setIsAuthenticated] = useState(false)

  useEffect(() => {
    const token = localStorage.getItem('token')
    if (token) {
      setIsAuthenticated(true)
      router.push('/dashboard')
    } else {
      setLoading(false)
    }
  }, [router])

  if (loading) {
    return (
      <Box display="flex" justifyContent="center" alignItems="center" minHeight="100vh">
        <CircularProgress />
      </Box>
    )
  }

  return (
    <Container maxWidth="md">
      <Box
        display="flex"
        flexDirection="column"
        alignItems="center"
        justifyContent="center"
        minHeight="100vh"
        textAlign="center"
        gap={4}
      >
        <CloudIcon sx={{ fontSize: 80, color: '#1976d2' }} />
        <Typography variant="h2" component="h1" gutterBottom>
          CloudOps
        </Typography>
        <Typography variant="h5" color="text.secondary" gutterBottom>
          Cloud Infrastructure Management Platform
        </Typography>
        <Typography variant="body1" color="text.secondary" sx={{ maxWidth: 600 }}>
          Manage your AWS infrastructure, Kubernetes clusters, and deployments
          all in one place.
        </Typography>
        <Box display="flex" gap={2}>
          <Button
            variant="contained"
            size="large"
            onClick={() => router.push('/login')}
          >
            Sign In
          </Button>
          <Button
            variant="outlined"
            size="large"
            onClick={() => router.push('/register')}
          >
            Get Started
          </Button>
        </Box>
      </Box>
    </Container>
  )
}

import { useState } from 'react'
